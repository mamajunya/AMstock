use crate::types::{Order, Trade, OrderSide, OrderType};
use crate::order_book::OrderBook;
use crate::redis_client::RedisClient;
use anyhow::Result;
use std::collections::HashMap;
use uuid::Uuid;

/// 撮合引擎
/// 
/// 负责管理多个股票的订单簿并执行撮合逻辑
pub struct MatchingEngine {
    redis_url: String,
    order_books: HashMap<String, OrderBook>,
}

impl MatchingEngine {
    pub fn new(redis_url: String) -> Self {
        Self {
            redis_url,
            order_books: HashMap::new(),
        }
    }
    
    /// 提交订单
    pub async fn submit_order(&mut self, order: Order) -> Result<Vec<Trade>> {
        let symbol = order.symbol.clone();
        
        // 检查订单簿是否存在
        if !self.order_books.contains_key(&symbol) {
            // 创建新的 Redis 客户端和订单簿
            let redis_client = RedisClient::new(&self.redis_url).await?;
            let order_book = OrderBook::new(symbol.clone(), redis_client);
            self.order_books.insert(symbol.clone(), order_book);
        }
        
        // 尝试撮合订单
        let trades = self.try_match_order(&order).await?;
        
        // 如果订单未完全成交，添加到订单簿
        let filled_quantity: i64 = trades.iter().map(|t| t.quantity).sum();
        if filled_quantity < order.quantity {
            let order_book = self.order_books.get_mut(&symbol).unwrap();
            let mut remaining_order = order.clone();
            remaining_order.quantity -= filled_quantity;
            order_book.add_order(remaining_order).await?;
        }
        
        Ok(trades)
    }
    
    /// 尝试撮合订单
    async fn try_match_order(&mut self, order: &Order) -> Result<Vec<Trade>> {
        let symbol = &order.symbol;
        
        // 检查订单簿是否存在
        if !self.order_books.contains_key(symbol) {
            return Ok(Vec::new());
        }
        
        // 对于市价单，直接撮合
        if order.order_type == OrderType::Market {
            return self.match_order_internal(order).await;
        }
        
        // 对于限价单，检查是否可以立即成交
        let can_match = {
            let order_book = self.order_books.get_mut(symbol).unwrap();
            match order.side {
                OrderSide::Buy => {
                    if let Some(best_ask) = order_book.get_best_ask().await? {
                        if let Some(limit_price) = order.price {
                            limit_price >= best_ask.price.unwrap_or(f64::MAX)
                        } else {
                            true
                        }
                    } else {
                        false
                    }
                }
                OrderSide::Sell => {
                    if let Some(best_bid) = order_book.get_best_bid().await? {
                        if let Some(limit_price) = order.price {
                            limit_price <= best_bid.price.unwrap_or(0.0)
                        } else {
                            true
                        }
                    } else {
                        false
                    }
                }
            }
        };
        
        if can_match {
            self.match_order_internal(order).await
        } else {
            Ok(Vec::new())
        }
    }
    
    /// 撮合订单（内部方法）
    async fn match_order_internal(&mut self, order: &Order) -> Result<Vec<Trade>> {
        let symbol = &order.symbol;
        let order_book = match self.order_books.get_mut(symbol) {
            Some(ob) => ob,
            None => return Ok(Vec::new()),
        };
        
        let mut trades = Vec::new();
        let mut remaining_quantity = order.quantity;
        
        // 获取流动性和波动率（简化版本，实际应从公司数据获取）
        let liquidity = order_book.get_depth(
            if order.side == OrderSide::Buy { OrderSide::Sell } else { OrderSide::Buy }
        ).await? as f64;
        let volatility = 0.02; // 2% 默认波动率
        
        while remaining_quantity > 0 {
            // 获取对手方最佳订单
            let best_counter_order = match order.side {
                OrderSide::Buy => order_book.get_best_ask().await?,
                OrderSide::Sell => order_book.get_best_bid().await?,
            };
            
            let counter_order = match best_counter_order {
                Some(o) => o,
                None => break, // 没有对手方订单
            };
            
            // 检查价格是否匹配
            if let Some(limit_price) = order.price {
                let counter_price = counter_order.price.unwrap_or(0.0);
                match order.side {
                    OrderSide::Buy if limit_price < counter_price => break,
                    OrderSide::Sell if limit_price > counter_price => break,
                    _ => {}
                }
            }
            
            // 计算成交数量
            let trade_quantity = remaining_quantity.min(counter_order.remaining_quantity());
            
            // 计算基础价格（使用taker价格）
            let base_price = counter_order.price.unwrap_or(0.0);
            
            // 计算Kyle Lambda市场冲击
            let kyle_lambda = Self::calculate_kyle_lambda(liquidity, volatility);
            let market_impact = if liquidity > 0.0 {
                kyle_lambda * (trade_quantity as f64 / liquidity.sqrt())
            } else {
                0.0
            };
            
            // 确定maker/taker
            let is_maker_buyer = order.side == OrderSide::Sell;
            
            // 创建交易记录
            let trade = Trade::new(
                order.symbol.clone(),
                if order.side == OrderSide::Buy { order.player_id.clone() } else { counter_order.player_id.clone() },
                if order.side == OrderSide::Sell { order.player_id.clone() } else { counter_order.player_id.clone() },
                if order.side == OrderSide::Buy { order.id } else { counter_order.id },
                if order.side == OrderSide::Sell { order.id } else { counter_order.id },
                base_price,
                if order.side == OrderSide::Buy { market_impact } else { -market_impact },
                trade_quantity,
                is_maker_buyer,
            );
            
            trades.push(trade);
            
            // 更新订单状态
            order_book.fill_order(counter_order.id, trade_quantity).await?;
            remaining_quantity -= trade_quantity;
        }
        
        Ok(trades)
    }
    
    /// 计算Kyle Lambda
    fn calculate_kyle_lambda(liquidity: f64, volatility: f64) -> f64 {
        if liquidity <= 0.0 {
            return 0.0;
        }
        
        // Kyle Lambda: λ = volatility / sqrt(liquidity)
        let base_lambda = volatility / liquidity.sqrt();
        
        // 缩放到合理范围
        base_lambda * 0.1
    }
    
    /// 取消订单
    pub async fn cancel_order(&mut self, order_id: &str, player_id: &str) -> Result<()> {
        // 将字符串转换为 Uuid
        let order_uuid = Uuid::parse_str(order_id)?;
        
        // 遍历所有订单簿查找订单
        for order_book in self.order_books.values_mut() {
            if let Ok(Some(order)) = order_book.get_order(order_uuid).await {
                if order.player_id == player_id {
                    order_book.cancel_order(order_uuid).await?;
                    return Ok(());
                } else {
                    anyhow::bail!("player_id does not match order owner");
                }
            }
        }
        
        anyhow::bail!("order not found");
    }
    
    /// 获取订单簿深度
    /// 返回 (bids, asks)，每个元素为 (price, quantity, order_count)
    pub async fn get_order_book(
        &mut self,
        symbol: &str,
        depth: usize,
    ) -> Result<(Vec<(f64, i64, usize)>, Vec<(f64, i64, usize)>)> {
        if let Some(order_book) = self.order_books.get_mut(symbol) {
            // 获取订单簿快照
            let snapshot = order_book.get_snapshot().await?;
            
            // 转换为所需格式并限制深度
            let bids: Vec<(f64, i64, usize)> = snapshot.bids
                .into_iter()
                .take(depth)
                .map(|level| (level.price, level.quantity, level.order_count))
                .collect();
            
            let asks: Vec<(f64, i64, usize)> = snapshot.asks
                .into_iter()
                .take(depth)
                .map(|level| (level.price, level.quantity, level.order_count))
                .collect();
            
            Ok((bids, asks))
        } else {
            Ok((Vec::new(), Vec::new()))
        }
    }
    
    /// 获取订单信息
    pub async fn get_order(&mut self, order_id: &str) -> Result<Option<Order>> {
        // 将字符串转换为 Uuid
        let order_uuid = Uuid::parse_str(order_id)?;
        
        for order_book in self.order_books.values_mut() {
            if let Ok(Some(order)) = order_book.get_order(order_uuid).await {
                return Ok(Some(order));
            }
        }
        Ok(None)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::types::{OrderType, OrderSide};
    
    #[tokio::test]
    async fn test_matching_engine_creation() {
        let engine = MatchingEngine::new("redis://localhost".to_string());
        assert_eq!(engine.order_books.len(), 0);
    }
    
    #[tokio::test]
    async fn test_submit_order() {
        let _engine = MatchingEngine::new("redis://localhost".to_string());
        
        let _order = Order::new(
            "player1".to_string(),
            "AAPL".to_string(),
            OrderSide::Buy,
            OrderType::Limit,
            100,
            Some(150.0),
        );
        
        // Note: This will fail without Redis, but demonstrates the API
        // let result = engine.submit_order(order).await;
        // assert!(result.is_ok());
        // let trades = result.unwrap();
        // assert!(trades.is_empty()); // No matching orders initially
    }
}


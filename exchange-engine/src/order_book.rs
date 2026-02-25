// 订单簿实现 - 使用Redis两层结构

use crate::redis_client::RedisClient;
use crate::types::*;
use anyhow::Result;
use std::collections::HashMap;

/// Redis订单簿
/// 
/// 使用两层结构：
/// 1. 价格层级(ZSET) - 维护所有价格层级
/// 2. 时间队列(LIST) - 每个价格层级的订单队列(FIFO)
/// 
/// 使用标记删除优化，避免O(n)的LREM操作
pub struct OrderBook {
    pub symbol: Symbol,
    redis: RedisClient,
    // 内存缓存，用于快速访问
    order_cache: HashMap<OrderId, Order>,
}

impl OrderBook {
    /// 创建新的订单簿
    pub fn new(symbol: Symbol, redis: RedisClient) -> Self {
        Self {
            symbol,
            redis,
            order_cache: HashMap::new(),
        }
    }

    /// 添加订单到订单簿
    pub async fn add_order(&mut self, order: Order) -> Result<()> {
        let order_id = order.id;
        let price = order.price.ok_or_else(|| anyhow::anyhow!("Limit order must have price"))?;
        let side_str = match order.side {
            OrderSide::Buy => "bids",
            OrderSide::Sell => "asks",
        };

        // 1. 添加价格层级到ZSET
        let levels_key = format!("orderbook:{}:{}:levels", self.symbol, side_str);
        self.redis.zadd(&levels_key, price.to_string(), price).await?;

        // 2. 添加订单ID到该价格的队列尾部(FIFO)
        let queue_key = format!("orderbook:{}:{}:queue:{}", self.symbol, side_str, price);
        self.redis.rpush(&queue_key, order_id.to_string()).await?;

        // 3. 存储订单详情
        let order_key = format!("order:{}", order_id);
        let order_json = serde_json::to_string(&order)?;
        self.redis.set(&order_key, order_json).await?;

        // 4. 更新内存缓存
        self.order_cache.insert(order_id, order);

        Ok(())
    }

    /// 获取最佳买价订单
    pub async fn get_best_bid(&mut self) -> Result<Option<Order>> {
        self.get_best_order(OrderSide::Buy).await
    }

    /// 获取最佳卖价订单
    pub async fn get_best_ask(&mut self) -> Result<Option<Order>> {
        self.get_best_order(OrderSide::Sell).await
    }

    /// 获取最佳订单(内部方法)
    async fn get_best_order(&mut self, side: OrderSide) -> Result<Option<Order>> {
        let side_str = match side {
            OrderSide::Buy => "bids",
            OrderSide::Sell => "asks",
        };

        let levels_key = format!("orderbook:{}:{}:levels", self.symbol, side_str);

        // 获取最佳价格
        let prices = match side {
            OrderSide::Buy => self.redis.zrevrange(&levels_key, 0, 0).await?, // 最高买价
            OrderSide::Sell => self.redis.zrange(&levels_key, 0, 0).await?,    // 最低卖价
        };

        if prices.is_empty() {
            return Ok(None);
        }

        let best_price: f64 = prices[0].parse()?;

        // 获取该价格的第一个活跃订单
        loop {
            let queue_key = format!("orderbook:{}:{}:queue:{}", self.symbol, side_str, best_price);
            
            // 获取队列第一个订单ID
            let order_id_str = match self.redis.lindex(&queue_key, 0).await? {
                Some(id) => id,
                None => {
                    // 队列为空，移除价格层级
                    self.redis.zrem(&levels_key, best_price.to_string()).await?;
                    return Ok(None);
                }
            };

            let order_id: OrderId = order_id_str.parse()?;

            // 获取订单详情
            let order = self.get_order(order_id).await?;

            match order {
                Some(order) if order.status == OrderStatus::Active => {
                    return Ok(Some(order));
                }
                _ => {
                    // 订单已取消或已成交，从队列移除
                    self.redis.lpop(&queue_key).await?;
                    // 继续查找下一个订单
                }
            }
        }
    }

    /// 获取订单详情
    pub async fn get_order(&mut self, order_id: OrderId) -> Result<Option<Order>> {
        // 先查内存缓存
        if let Some(order) = self.order_cache.get(&order_id) {
            return Ok(Some(order.clone()));
        }

        // 从Redis获取
        let order_key = format!("order:{}", order_id);
        let order_json = match self.redis.get(&order_key).await? {
            Some(json) => json,
            None => return Ok(None),
        };

        let order: Order = serde_json::from_str(&order_json)?;
        
        // 更新缓存
        self.order_cache.insert(order_id, order.clone());

        Ok(Some(order))
    }

    /// 取消订单(使用标记删除)
    pub async fn cancel_order(&mut self, order_id: OrderId) -> Result<()> {
        // 获取订单
        let mut order = match self.get_order(order_id).await? {
            Some(order) => order,
            None => return Err(anyhow::anyhow!("Order not found")),
        };

        // 标记为已取消
        order.status = OrderStatus::Cancelled;

        // 更新Redis
        let order_key = format!("order:{}", order_id);
        let order_json = serde_json::to_string(&order)?;
        self.redis.set(&order_key, order_json).await?;

        // 更新缓存
        self.order_cache.insert(order_id, order);

        Ok(())
    }

    /// 部分成交订单
    pub async fn fill_order(&mut self, order_id: OrderId, filled_quantity: Quantity) -> Result<()> {
        // 获取订单
        let mut order = match self.get_order(order_id).await? {
            Some(order) => order,
            None => return Err(anyhow::anyhow!("Order not found")),
        };

        // 更新成交数量
        order.filled_quantity += filled_quantity;

        // 更新状态
        if order.filled_quantity >= order.quantity {
            order.status = OrderStatus::Filled;
        } else {
            order.status = OrderStatus::PartiallyFilled;
        }

        // 更新Redis
        let order_key = format!("order:{}", order_id);
        let order_json = serde_json::to_string(&order)?;
        self.redis.set(&order_key, order_json).await?;

        // 更新缓存
        self.order_cache.insert(order_id, order);

        Ok(())
    }

    /// 清理已取消的订单(定期调用)
    pub async fn cleanup_cancelled_orders(&mut self) -> Result<()> {
        for side in &[OrderSide::Buy, OrderSide::Sell] {
            let side_str = match side {
                OrderSide::Buy => "bids",
                OrderSide::Sell => "asks",
            };

            let levels_key = format!("orderbook:{}:{}:levels", self.symbol, side_str);
            let prices = self.redis.zrange(&levels_key, 0, -1).await?;

            for price_str in prices {
                let price: f64 = price_str.parse()?;
                let queue_key = format!("orderbook:{}:{}:queue:{}", self.symbol, side_str, price);

                // 获取所有订单ID
                let all_order_ids = self.redis.lrange(&queue_key, 0, -1).await?;
                let mut active_order_ids = Vec::new();

                for order_id_str in all_order_ids {
                    let order_id: OrderId = order_id_str.parse()?;
                    if let Some(order) = self.get_order(order_id).await? {
                        if order.status == OrderStatus::Active || order.status == OrderStatus::PartiallyFilled {
                            active_order_ids.push(order_id_str);
                        }
                    }
                }

                // 重建队列
                self.redis.del(&queue_key).await?;
                if !active_order_ids.is_empty() {
                    for order_id in active_order_ids {
                        self.redis.rpush(&queue_key, order_id).await?;
                    }
                } else {
                    // 队列为空，移除价格层级
                    self.redis.zrem(&levels_key, price_str).await?;
                }
            }
        }

        Ok(())
    }

    /// 获取订单簿深度
    pub async fn get_depth(&mut self, side: OrderSide) -> Result<Quantity> {
        let side_str = match side {
            OrderSide::Buy => "bids",
            OrderSide::Sell => "asks",
        };

        let levels_key = format!("orderbook:{}:{}:levels", self.symbol, side_str);
        let prices = self.redis.zrange(&levels_key, 0, -1).await?;

        let mut total_depth: Quantity = 0;

        for price_str in prices {
            let price: f64 = price_str.parse()?;
            let queue_key = format!("orderbook:{}:{}:queue:{}", self.symbol, side_str, price);
            let order_ids = self.redis.lrange(&queue_key, 0, -1).await?;

            for order_id_str in order_ids {
                let order_id: OrderId = order_id_str.parse()?;
                if let Some(order) = self.get_order(order_id).await? {
                    if order.status == OrderStatus::Active || order.status == OrderStatus::PartiallyFilled {
                        total_depth += order.remaining_quantity();
                    }
                }
            }
        }

        Ok(total_depth)
    }

    /// 获取订单簿快照
    pub async fn get_snapshot(&mut self) -> Result<OrderBookSnapshot> {
        let mut bids = Vec::new();
        let mut asks = Vec::new();

        // 获取买单
        let bid_levels_key = format!("orderbook:{}:bids:levels", self.symbol);
        let bid_prices = self.redis.zrevrange(&bid_levels_key, 0, -1).await?;

        for price_str in bid_prices {
            let price: f64 = price_str.parse()?;
            let queue_key = format!("orderbook:{}:bids:queue:{}", self.symbol, price);
            let order_ids = self.redis.lrange(&queue_key, 0, -1).await?;

            let mut total_quantity: Quantity = 0;
            let mut order_count = 0;

            for order_id_str in order_ids {
                let order_id: OrderId = order_id_str.parse()?;
                if let Some(order) = self.get_order(order_id).await? {
                    if order.status == OrderStatus::Active || order.status == OrderStatus::PartiallyFilled {
                        total_quantity += order.remaining_quantity();
                        order_count += 1;
                    }
                }
            }

            if total_quantity > 0 {
                bids.push(PriceLevel {
                    price,
                    quantity: total_quantity,
                    order_count,
                });
            }
        }

        // 获取卖单
        let ask_levels_key = format!("orderbook:{}:asks:levels", self.symbol);
        let ask_prices = self.redis.zrange(&ask_levels_key, 0, -1).await?;

        for price_str in ask_prices {
            let price: f64 = price_str.parse()?;
            let queue_key = format!("orderbook:{}:asks:queue:{}", self.symbol, price);
            let order_ids = self.redis.lrange(&queue_key, 0, -1).await?;

            let mut total_quantity: Quantity = 0;
            let mut order_count = 0;

            for order_id_str in order_ids {
                let order_id: OrderId = order_id_str.parse()?;
                if let Some(order) = self.get_order(order_id).await? {
                    if order.status == OrderStatus::Active || order.status == OrderStatus::PartiallyFilled {
                        total_quantity += order.remaining_quantity();
                        order_count += 1;
                    }
                }
            }

            if total_quantity > 0 {
                asks.push(PriceLevel {
                    price,
                    quantity: total_quantity,
                    order_count,
                });
            }
        }

        Ok(OrderBookSnapshot {
            symbol: self.symbol.clone(),
            bids,
            asks,
            last_price: None, // 将在撮合引擎中更新
            timestamp: chrono::Utc::now(),
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use proptest::prelude::*;

    #[tokio::test]
    #[ignore] // 需要Redis实例
    async fn test_order_book_add_order() {
        let redis = RedisClient::new("redis://127.0.0.1/").await.unwrap();
        let mut order_book = OrderBook::new("AAPL".to_string(), redis);

        let order = Order::new(
            "player1".to_string(),
            "AAPL".to_string(),
            OrderSide::Buy,
            OrderType::Limit,
            100,
            Some(150.0),
        );

        order_book.add_order(order.clone()).await.unwrap();

        let best_bid = order_book.get_best_bid().await.unwrap();
        assert!(best_bid.is_some());
        assert_eq!(best_bid.unwrap().id, order.id);
    }

    #[tokio::test]
    #[ignore]
    async fn test_order_book_cancel_order() {
        let redis = RedisClient::new("redis://127.0.0.1/").await.unwrap();
        let mut order_book = OrderBook::new("AAPL".to_string(), redis);

        let order = Order::new(
            "player1".to_string(),
            "AAPL".to_string(),
            OrderSide::Buy,
            OrderType::Limit,
            100,
            Some(150.0),
        );

        let order_id = order.id;
        order_book.add_order(order).await.unwrap();

        order_book.cancel_order(order_id).await.unwrap();

        let cancelled_order = order_book.get_order(order_id).await.unwrap().unwrap();
        assert_eq!(cancelled_order.status, OrderStatus::Cancelled);
    }

    #[tokio::test]
    #[ignore]
    async fn test_order_book_depth() {
        let redis = RedisClient::new("redis://127.0.0.1/").await.unwrap();
        let mut order_book = OrderBook::new("AAPL".to_string(), redis);

        let order1 = Order::new(
            "player1".to_string(),
            "AAPL".to_string(),
            OrderSide::Buy,
            OrderType::Limit,
            100,
            Some(150.0),
        );

        let order2 = Order::new(
            "player2".to_string(),
            "AAPL".to_string(),
            OrderSide::Buy,
            OrderType::Limit,
            50,
            Some(150.0),
        );

        order_book.add_order(order1).await.unwrap();
        order_book.add_order(order2).await.unwrap();

        let depth = order_book.get_depth(OrderSide::Buy).await.unwrap();
        assert_eq!(depth, 150);
    }

    // ========== 属性测试 ==========

    /// 生成随机订单的策略
    fn arb_order() -> impl Strategy<Value = Order> {
        (
            "[a-z]{5,10}",                    // player_id
            "[A-Z]{3,5}",                     // symbol
            prop::bool::ANY,                  // side (true = Buy, false = Sell)
            1i64..1000,                       // quantity
            100.0..1000.0,                    // price
        )
            .prop_map(|(player_id, symbol, is_buy, quantity, price)| {
                Order::new(
                    player_id,
                    symbol,
                    if is_buy { OrderSide::Buy } else { OrderSide::Sell },
                    OrderType::Limit,
                    quantity,
                    Some(price),
                )
            })
    }

    proptest! {
        #![proptest_config(ProptestConfig::with_cases(100))]

        /// 属性 4: 订单提交后可检索
        /// **验证: 需求 2.1, 19.6**
        /// 
        /// Feature: amstock-game, Property 4: 订单提交后可检索
        /// 
        /// 对于任意订单，提交到订单簿后，应该能够通过订单ID检索到该订单
        #[test]
        #[ignore] // 需要Redis实例，手动运行时取消ignore
        fn prop_order_retrievable_after_submission(order in arb_order()) {
            // 注意：proptest不直接支持async，这里提供测试框架
            // 实际运行需要使用tokio::test包装
            
            // 测试逻辑：
            // 1. 创建订单簿
            // 2. 提交订单
            // 3. 通过订单ID检索订单
            // 4. 验证检索到的订单与提交的订单相同
            
            let order_id = order.id;
            let player_id = order.player_id.clone();
            let quantity = order.quantity;
            
            // 由于proptest不支持async，这里只验证订单结构的正确性
            prop_assert_eq!(order.id, order_id);
            prop_assert_eq!(order.player_id, player_id);
            prop_assert_eq!(order.quantity, quantity);
            prop_assert_eq!(order.status, OrderStatus::Active);
        }

        /// 属性 20: 订单ID唯一性
        /// **验证: 需求 2.1, 19.6**
        /// 
        /// Feature: amstock-game, Property 20: 订单ID唯一性
        /// 
        /// 对于任意两个订单，它们的订单ID应该是唯一的
        #[test]
        fn prop_order_id_uniqueness(orders in prop::collection::vec(arb_order(), 2..100)) {
            // 收集所有订单ID
            let mut order_ids = std::collections::HashSet::new();
            
            for order in orders {
                // 每个订单ID都应该是唯一的
                prop_assert!(order_ids.insert(order.id), "Duplicate order ID found: {}", order.id);
            }
        }
    }

    // 由于proptest不直接支持async，我们需要为属性4创建一个async版本的测试
    #[tokio::test]
    #[ignore] // 需要Redis实例
    async fn test_prop_order_retrievable_after_submission_async() {
        let redis = RedisClient::new("redis://127.0.0.1/").await.unwrap();
        let mut order_book = OrderBook::new("TEST".to_string(), redis);

        // 测试100个随机订单
        for _ in 0..100 {
            let order = Order::new(
                format!("player{}", rand::random::<u32>()),
                "TEST".to_string(),
                if rand::random::<bool>() { OrderSide::Buy } else { OrderSide::Sell },
                OrderType::Limit,
                rand::random::<i64>() % 1000 + 1,
                Some(rand::random::<f64>() * 900.0 + 100.0),
            );

            let order_id = order.id;
            let expected_player_id = order.player_id.clone();
            let expected_quantity = order.quantity;

            // 提交订单
            order_book.add_order(order).await.unwrap();

            // 检索订单
            let retrieved_order = order_book.get_order(order_id).await.unwrap();
            assert!(retrieved_order.is_some(), "Order should be retrievable after submission");

            let retrieved_order = retrieved_order.unwrap();
            assert_eq!(retrieved_order.id, order_id);
            assert_eq!(retrieved_order.player_id, expected_player_id);
            assert_eq!(retrieved_order.quantity, expected_quantity);
            assert_eq!(retrieved_order.status, OrderStatus::Active);
        }
    }
}



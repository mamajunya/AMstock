use crate::types::*;
use anyhow::Result;
use std::collections::HashMap;
use std::sync::{Arc, Mutex};
use uuid::Uuid;

/// 玩家账户
#[derive(Debug, Clone)]
pub struct PlayerAccount {
    pub player_id: PlayerId,
    pub cash: f64,
    pub positions: HashMap<Symbol, i64>,
}

impl PlayerAccount {
    pub fn new(player_id: PlayerId, initial_cash: f64) -> Self {
        Self {
            player_id,
            cash: initial_cash,
            positions: HashMap::new(),
        }
    }

    pub fn get_position(&self, symbol: &Symbol) -> i64 {
        *self.positions.get(symbol).unwrap_or(&0)
    }
}

/// 预留记录
#[derive(Debug, Clone)]
struct Reservation {
    id: ReservationId,
    player_id: PlayerId,
    reservation_type: ReservationType,
}

/// 清算引擎
/// 
/// 负责资金和持仓的预留和结算，防止负资金交易和无限杠杆
pub struct ClearingEngine {
    // 玩家账户
    accounts: Arc<Mutex<HashMap<PlayerId, PlayerAccount>>>,
    
    // 预留的现金
    reserved_cash: Arc<Mutex<HashMap<PlayerId, f64>>>,
    
    // 预留的持仓
    reserved_positions: Arc<Mutex<HashMap<(PlayerId, Symbol), i64>>>,
    
    // 预留记录
    reservations: Arc<Mutex<HashMap<ReservationId, Reservation>>>,
    
    // 待结算的交易
    pending_settlements: Arc<Mutex<HashMap<PlayerId, Vec<PendingTrade>>>>,
    
    // 手续费率
    fee_rate: f64,
}

/// 待结算交易
#[derive(Debug, Clone)]
struct PendingTrade {
    symbol: Symbol,
    buyer_id: PlayerId,
    seller_id: PlayerId,
    execution_price: f64,
    quantity: i64,
}

impl ClearingEngine {
    /// 创建新的清算引擎
    pub fn new(fee_rate: f64) -> Self {
        Self {
            accounts: Arc::new(Mutex::new(HashMap::new())),
            reserved_cash: Arc::new(Mutex::new(HashMap::new())),
            reserved_positions: Arc::new(Mutex::new(HashMap::new())),
            reservations: Arc::new(Mutex::new(HashMap::new())),
            pending_settlements: Arc::new(Mutex::new(HashMap::new())),
            fee_rate,
        }
    }

    /// 创建玩家账户
    pub fn create_account(&self, player_id: PlayerId, initial_cash: f64) -> Result<()> {
        let mut accounts = self.accounts.lock().unwrap();
        
        if accounts.contains_key(&player_id) {
            return Err(anyhow::anyhow!("Account already exists"));
        }

        accounts.insert(player_id.clone(), PlayerAccount::new(player_id, initial_cash));
        Ok(())
    }

    /// 获取玩家账户
    pub fn get_account(&self, player_id: &PlayerId) -> Result<PlayerAccount> {
        let accounts = self.accounts.lock().unwrap();
        accounts.get(player_id)
            .cloned()
            .ok_or_else(|| anyhow::anyhow!("Account not found"))
    }

    /// 为订单预留资金/持仓
    /// 
    /// 买单需要预留现金，卖单需要预留持仓
    /// 考虑滑点缓冲和手续费
    pub fn reserve_for_order(
        &self,
        player_id: &PlayerId,
        symbol: &Symbol,
        side: OrderSide,
        quantity: i64,
        estimated_price: f64,
    ) -> Result<ReservationId> {
        let reservation_id = Uuid::new_v4();

        match side {
            OrderSide::Buy => {
                // 买单需要预留现金
                // 使用最坏情况估算：估算价格 + 5%滑点缓冲 + 手续费
                let slippage_buffer = 1.05;
                let required_cash = estimated_price * quantity as f64 * slippage_buffer * (1.0 + self.fee_rate);

                let account = self.get_account(player_id)?;
                let mut reserved_cash = self.reserved_cash.lock().unwrap();
                
                let current_reserved = reserved_cash.get(player_id).copied().unwrap_or(0.0);
                let available_cash = account.cash - current_reserved;

                if available_cash < required_cash {
                    return Err(ClearError::InsufficientCash.into());
                }

                // 预留现金
                *reserved_cash.entry(player_id.clone()).or_insert(0.0) += required_cash;

                // 记录预留
                let mut reservations = self.reservations.lock().unwrap();
                reservations.insert(
                    reservation_id,
                    Reservation {
                        id: reservation_id,
                        player_id: player_id.clone(),
                        reservation_type: ReservationType::Cash { amount: required_cash },
                    },
                );
            }
            OrderSide::Sell => {
                // 卖单需要预留持仓
                let account = self.get_account(player_id)?;
                let mut reserved_positions = self.reserved_positions.lock().unwrap();

                let position = account.get_position(symbol);
                let current_reserved = reserved_positions.get(&(player_id.clone(), symbol.clone())).copied().unwrap_or(0);
                let available_position = position - current_reserved;

                if available_position < quantity {
                    return Err(ClearError::InsufficientPosition.into());
                }

                // 预留持仓
                *reserved_positions.entry((player_id.clone(), symbol.clone())).or_insert(0) += quantity;

                // 记录预留
                let mut reservations = self.reservations.lock().unwrap();
                reservations.insert(
                    reservation_id,
                    Reservation {
                        id: reservation_id,
                        player_id: player_id.clone(),
                        reservation_type: ReservationType::Position {
                            symbol: symbol.clone(),
                            quantity,
                        },
                    },
                );
            }
        }

        Ok(reservation_id)
    }

    /// 释放预留
    pub fn release_reservation(&self, reservation_id: ReservationId) -> Result<()> {
        let mut reservations = self.reservations.lock().unwrap();
        
        let reservation = reservations.remove(&reservation_id)
            .ok_or(ClearError::ReservationNotFound)?;

        match reservation.reservation_type {
            ReservationType::Cash { amount } => {
                let mut reserved_cash = self.reserved_cash.lock().unwrap();
                if let Some(reserved) = reserved_cash.get_mut(&reservation.player_id) {
                    *reserved -= amount;
                    if *reserved <= 0.0 {
                        reserved_cash.remove(&reservation.player_id);
                    }
                }
            }
            ReservationType::Position { symbol, quantity } => {
                let mut reserved_positions = self.reserved_positions.lock().unwrap();
                let key = (reservation.player_id.clone(), symbol);
                if let Some(reserved) = reserved_positions.get_mut(&key) {
                    *reserved -= quantity;
                    if *reserved <= 0 {
                        reserved_positions.remove(&key);
                    }
                }
            }
        }

        Ok(())
    }

    /// 结算交易(批量原子)
    /// 
    /// 为了防止并发穿仓，使用批量原子结算
    pub fn settle_trade(
        &self,
        symbol: Symbol,
        buyer_id: PlayerId,
        seller_id: PlayerId,
        execution_price: f64,
        quantity: i64,
    ) -> Result<()> {
        // 添加到待结算队列
        let mut pending = self.pending_settlements.lock().unwrap();
        
        let trade = PendingTrade {
            symbol,
            buyer_id: buyer_id.clone(),
            seller_id: seller_id.clone(),
            execution_price,
            quantity,
        };

        pending.entry(buyer_id.clone()).or_insert_with(Vec::new).push(trade.clone());
        pending.entry(seller_id.clone()).or_insert_with(Vec::new).push(trade);

        // 立即执行批量结算
        drop(pending); // 释放锁
        self.settle_player_trades_atomic(&buyer_id)?;
        self.settle_player_trades_atomic(&seller_id)?;

        Ok(())
    }

    /// 批量原子结算玩家的所有待结算交易
    fn settle_player_trades_atomic(&self, player_id: &PlayerId) -> Result<()> {
        let mut pending = self.pending_settlements.lock().unwrap();
        
        let trades = match pending.remove(player_id) {
            Some(trades) if !trades.is_empty() => trades,
            _ => return Ok(()), // 没有待结算交易
        };

        // 聚合所有需求
        let mut total_cash_required = 0.0;
        let mut total_cash_received = 0.0;
        let mut position_changes: HashMap<Symbol, i64> = HashMap::new();

        for trade in &trades {
            if &trade.buyer_id == player_id {
                // 作为买方
                let cost = trade.execution_price * trade.quantity as f64 * (1.0 + self.fee_rate);
                total_cash_required += cost;
                *position_changes.entry(trade.symbol.clone()).or_insert(0) += trade.quantity;
            }

            if &trade.seller_id == player_id {
                // 作为卖方
                let revenue = trade.execution_price * trade.quantity as f64 * (1.0 - self.fee_rate);
                total_cash_received += revenue;
                *position_changes.entry(trade.symbol.clone()).or_insert(0) -= trade.quantity;
            }
        }

        // 一次性检查
        let mut accounts = self.accounts.lock().unwrap();
        let account = accounts.get_mut(player_id)
            .ok_or_else(|| anyhow::anyhow!("Account not found"))?;

        let net_cash_change = total_cash_received - total_cash_required;
        let final_cash = account.cash + net_cash_change;

        if final_cash < 0.0 {
            // 资金不足，回滚所有交易
            // 将交易重新加入待结算队列
            pending.insert(player_id.clone(), trades);
            return Err(anyhow::anyhow!("Insufficient funds after impact calculation"));
        }

        // 一次性更新
        account.cash = final_cash;
        for (symbol, change) in position_changes {
            *account.positions.entry(symbol).or_insert(0) += change;
        }

        // 释放预留
        let mut reserved_cash = self.reserved_cash.lock().unwrap();
        if total_cash_required > 0.0 {
            if let Some(reserved) = reserved_cash.get_mut(player_id) {
                *reserved -= total_cash_required;
                if *reserved <= 0.0 {
                    reserved_cash.remove(player_id);
                }
            }
        }

        let mut reserved_positions = self.reserved_positions.lock().unwrap();
        for trade in &trades {
            if &trade.seller_id == player_id {
                let key = (player_id.clone(), trade.symbol.clone());
                if let Some(reserved) = reserved_positions.get_mut(&key) {
                    *reserved -= trade.quantity;
                    if *reserved <= 0 {
                        reserved_positions.remove(&key);
                    }
                }
            }
        }

        Ok(())
    }

    /// 获取可用现金
    pub fn get_available_cash(&self, player_id: &PlayerId) -> Result<f64> {
        let account = self.get_account(player_id)?;
        let reserved_cash = self.reserved_cash.lock().unwrap();
        let reserved = reserved_cash.get(player_id).copied().unwrap_or(0.0);
        Ok(account.cash - reserved)
    }

    /// 获取可用持仓
    pub fn get_available_position(&self, player_id: &PlayerId, symbol: &Symbol) -> Result<i64> {
        let account = self.get_account(player_id)?;
        let reserved_positions = self.reserved_positions.lock().unwrap();
        let reserved = reserved_positions.get(&(player_id.clone(), symbol.clone())).copied().unwrap_or(0);
        Ok(account.get_position(symbol) - reserved)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use proptest::prelude::*;

    #[test]
    fn test_create_account() {
        let clearing_engine = ClearingEngine::new(0.001);
        
        clearing_engine.create_account("player1".to_string(), 10000.0).unwrap();
        
        let account = clearing_engine.get_account(&"player1".to_string()).unwrap();
        assert_eq!(account.cash, 10000.0);
        assert_eq!(account.positions.len(), 0);
    }

    #[test]
    fn test_reserve_cash_for_buy_order() {
        let clearing_engine = ClearingEngine::new(0.001);
        clearing_engine.create_account("player1".to_string(), 20000.0).unwrap(); // 增加初始资金

        let reservation_id = clearing_engine.reserve_for_order(
            &"player1".to_string(),
            &"AAPL".to_string(),
            OrderSide::Buy,
            100,
            150.0,
        ).unwrap();

        // 验证预留成功
        assert!(reservation_id != Uuid::nil());

        // 验证可用现金减少
        let available_cash = clearing_engine.get_available_cash(&"player1".to_string()).unwrap();
        assert!(available_cash < 20000.0);
    }

    #[test]
    fn test_reserve_position_for_sell_order() {
        let clearing_engine = ClearingEngine::new(0.001);
        clearing_engine.create_account("player1".to_string(), 10000.0).unwrap();

        // 先给玩家一些持仓
        {
            let mut accounts = clearing_engine.accounts.lock().unwrap();
            let account = accounts.get_mut(&"player1".to_string()).unwrap();
            account.positions.insert("AAPL".to_string(), 200);
        }

        let reservation_id = clearing_engine.reserve_for_order(
            &"player1".to_string(),
            &"AAPL".to_string(),
            OrderSide::Sell,
            100,
            150.0,
        ).unwrap();

        // 验证预留成功
        assert!(reservation_id != Uuid::nil());

        // 验证可用持仓减少
        let available_position = clearing_engine.get_available_position(
            &"player1".to_string(),
            &"AAPL".to_string(),
        ).unwrap();
        assert_eq!(available_position, 100);
    }

    #[test]
    fn test_insufficient_cash() {
        let clearing_engine = ClearingEngine::new(0.001);
        clearing_engine.create_account("player1".to_string(), 100.0).unwrap();

        let result = clearing_engine.reserve_for_order(
            &"player1".to_string(),
            &"AAPL".to_string(),
            OrderSide::Buy,
            100,
            150.0,
        );

        assert!(result.is_err());
    }

    #[test]
    fn test_insufficient_position() {
        let clearing_engine = ClearingEngine::new(0.001);
        clearing_engine.create_account("player1".to_string(), 10000.0).unwrap();

        let result = clearing_engine.reserve_for_order(
            &"player1".to_string(),
            &"AAPL".to_string(),
            OrderSide::Sell,
            100,
            150.0,
        );

        assert!(result.is_err());
    }

    #[test]
    fn test_settle_trade() {
        let clearing_engine = ClearingEngine::new(0.001);
        
        // 创建买方和卖方账户
        clearing_engine.create_account("buyer".to_string(), 20000.0).unwrap();
        clearing_engine.create_account("seller".to_string(), 10000.0).unwrap();

        // 给卖方一些持仓
        {
            let mut accounts = clearing_engine.accounts.lock().unwrap();
            let seller_account = accounts.get_mut(&"seller".to_string()).unwrap();
            seller_account.positions.insert("AAPL".to_string(), 200);
        }

        // 预留资金和持仓
        clearing_engine.reserve_for_order(
            &"buyer".to_string(),
            &"AAPL".to_string(),
            OrderSide::Buy,
            100,
            150.0,
        ).unwrap();

        clearing_engine.reserve_for_order(
            &"seller".to_string(),
            &"AAPL".to_string(),
            OrderSide::Sell,
            100,
            150.0,
        ).unwrap();

        // 结算交易
        clearing_engine.settle_trade(
            "AAPL".to_string(),
            "buyer".to_string(),
            "seller".to_string(),
            150.0,
            100,
        ).unwrap();

        // 验证买方
        let buyer_account = clearing_engine.get_account(&"buyer".to_string()).unwrap();
        assert!(buyer_account.cash < 20000.0); // 现金减少
        assert_eq!(buyer_account.get_position(&"AAPL".to_string()), 100); // 持仓增加

        // 验证卖方
        let seller_account = clearing_engine.get_account(&"seller".to_string()).unwrap();
        assert!(seller_account.cash > 10000.0); // 现金增加
        assert_eq!(seller_account.get_position(&"AAPL".to_string()), 100); // 持仓减少
    }

    #[test]
    fn test_release_reservation() {
        let clearing_engine = ClearingEngine::new(0.001);
        clearing_engine.create_account("player1".to_string(), 20000.0).unwrap(); // 增加初始资金

        let reservation_id = clearing_engine.reserve_for_order(
            &"player1".to_string(),
            &"AAPL".to_string(),
            OrderSide::Buy,
            100,
            150.0,
        ).unwrap();

        let available_before = clearing_engine.get_available_cash(&"player1".to_string()).unwrap();

        // 释放预留
        clearing_engine.release_reservation(reservation_id).unwrap();

        let available_after = clearing_engine.get_available_cash(&"player1".to_string()).unwrap();

        // 验证可用现金恢复
        assert!(available_after > available_before);
        assert_eq!(available_after, 20000.0);
    }

    // ========== 属性测试 ==========

    proptest! {
        #![proptest_config(ProptestConfig::with_cases(100))]

        /// 属性 31: 资金预留正确性
        /// **验证: 设计修正 1, 11**
        /// 
        /// Feature: amstock-game, Property 31: 资金预留正确性
        /// 
        /// 对于任意买单，预留的资金应该足够覆盖：
        /// 1. 订单金额
        /// 2. 滑点缓冲(5%)
        /// 3. 手续费
        #[test]
        fn prop_cash_reservation_correctness(
            initial_cash in 10000.0..100000.0f64,
            quantity in 1i64..1000,
            price in 10.0..1000.0f64,
        ) {
            let clearing_engine = ClearingEngine::new(0.001);
            clearing_engine.create_account("player1".to_string(), initial_cash).unwrap();

            // 尝试预留资金
            let result = clearing_engine.reserve_for_order(
                &"player1".to_string(),
                &"TEST".to_string(),
                OrderSide::Buy,
                quantity,
                price,
            );

            // 计算所需资金
            let slippage_buffer = 1.05;
            let fee_rate = 0.001;
            let required_cash = price * quantity as f64 * slippage_buffer * (1.0 + fee_rate);

            if initial_cash >= required_cash {
                // 资金充足，应该预留成功
                prop_assert!(result.is_ok(), "Should reserve successfully when cash is sufficient");
                
                // 验证可用现金正确减少
                let available_cash = clearing_engine.get_available_cash(&"player1".to_string()).unwrap();
                prop_assert!(available_cash < initial_cash, "Available cash should decrease");
                prop_assert!(available_cash >= 0.0, "Available cash should not be negative");
            } else {
                // 资金不足，应该预留失败
                prop_assert!(result.is_err(), "Should fail when cash is insufficient");
            }
        }

        /// 属性 32: 交易结算原子性
        /// **验证: 设计修正 1, 11**
        /// 
        /// Feature: amstock-game, Property 32: 交易结算原子性
        /// 
        /// 对于任意交易，结算应该是原子的：
        /// 1. 买方现金减少 = 卖方现金增加(扣除手续费)
        /// 2. 买方持仓增加 = 卖方持仓减少
        /// 3. 总资产守恒(现金 + 持仓价值)
        #[test]
        fn prop_trade_settlement_atomicity(
            buyer_cash in 10000.0..100000.0f64,
            seller_cash in 10000.0..100000.0f64,
            seller_position in 100i64..1000,
            trade_quantity in 1i64..100,
            trade_price in 10.0..1000.0f64,
        ) {
            // 确保交易数量不超过卖方持仓
            let trade_quantity = trade_quantity.min(seller_position);
            
            let clearing_engine = ClearingEngine::new(0.001);
            
            // 创建买方和卖方账户
            clearing_engine.create_account("buyer".to_string(), buyer_cash).unwrap();
            clearing_engine.create_account("seller".to_string(), seller_cash).unwrap();

            // 给卖方持仓
            {
                let mut accounts = clearing_engine.accounts.lock().unwrap();
                let seller_account = accounts.get_mut(&"seller".to_string()).unwrap();
                seller_account.positions.insert("TEST".to_string(), seller_position);
            }

            // 计算所需资金
            let slippage_buffer = 1.05;
            let fee_rate = 0.001;
            let required_cash = trade_price * trade_quantity as f64 * slippage_buffer * (1.0 + fee_rate);

            // 只在资金充足时进行测试
            if buyer_cash < required_cash {
                return Ok(());
            }

            // 预留资金和持仓
            clearing_engine.reserve_for_order(
                &"buyer".to_string(),
                &"TEST".to_string(),
                OrderSide::Buy,
                trade_quantity,
                trade_price,
            ).unwrap();

            clearing_engine.reserve_for_order(
                &"seller".to_string(),
                &"TEST".to_string(),
                OrderSide::Sell,
                trade_quantity,
                trade_price,
            ).unwrap();

            // 记录结算前的状态
            let buyer_before = clearing_engine.get_account(&"buyer".to_string()).unwrap();
            let seller_before = clearing_engine.get_account(&"seller".to_string()).unwrap();

            // 结算交易
            clearing_engine.settle_trade(
                "TEST".to_string(),
                "buyer".to_string(),
                "seller".to_string(),
                trade_price,
                trade_quantity,
            ).unwrap();

            // 验证结算后的状态
            let buyer_after = clearing_engine.get_account(&"buyer".to_string()).unwrap();
            let seller_after = clearing_engine.get_account(&"seller".to_string()).unwrap();

            // 验证持仓变化
            let buyer_position_change = buyer_after.get_position(&"TEST".to_string()) 
                - buyer_before.get_position(&"TEST".to_string());
            let seller_position_change = seller_after.get_position(&"TEST".to_string()) 
                - seller_before.get_position(&"TEST".to_string());

            prop_assert_eq!(buyer_position_change, trade_quantity, "Buyer position should increase by trade quantity");
            prop_assert_eq!(seller_position_change, -trade_quantity, "Seller position should decrease by trade quantity");

            // 验证现金变化
            let buyer_cash_change = buyer_after.cash - buyer_before.cash;
            let seller_cash_change = seller_after.cash - seller_before.cash;

            prop_assert!(buyer_cash_change < 0.0, "Buyer cash should decrease");
            prop_assert!(seller_cash_change > 0.0, "Seller cash should increase");

            // 验证买方支付 = 卖方收入 + 手续费
            let total_fees = -buyer_cash_change - seller_cash_change;
            prop_assert!(total_fees > 0.0, "Total fees should be positive");
            prop_assert!(total_fees < -buyer_cash_change * 0.01, "Fees should be reasonable");
        }
    }

    /// 测试多笔交易的原子性
    #[test]
    fn test_multiple_trades_atomicity() {
        let clearing_engine = ClearingEngine::new(0.001);
        
        // 创建账户
        clearing_engine.create_account("buyer".to_string(), 50000.0).unwrap();
        clearing_engine.create_account("seller".to_string(), 10000.0).unwrap();

        // 给卖方持仓
        {
            let mut accounts = clearing_engine.accounts.lock().unwrap();
            let seller_account = accounts.get_mut(&"seller".to_string()).unwrap();
            seller_account.positions.insert("AAPL".to_string(), 500);
        }

        // 预留资金和持仓
        clearing_engine.reserve_for_order(
            &"buyer".to_string(),
            &"AAPL".to_string(),
            OrderSide::Buy,
            300,
            150.0,
        ).unwrap();

        clearing_engine.reserve_for_order(
            &"seller".to_string(),
            &"AAPL".to_string(),
            OrderSide::Sell,
            300,
            150.0,
        ).unwrap();

        // 记录初始状态
        let buyer_initial = clearing_engine.get_account(&"buyer".to_string()).unwrap();
        let seller_initial = clearing_engine.get_account(&"seller".to_string()).unwrap();

        // 执行多笔小交易
        for _ in 0..3 {
            clearing_engine.settle_trade(
                "AAPL".to_string(),
                "buyer".to_string(),
                "seller".to_string(),
                150.0,
                100,
            ).unwrap();
        }

        // 验证最终状态
        let buyer_final = clearing_engine.get_account(&"buyer".to_string()).unwrap();
        let seller_final = clearing_engine.get_account(&"seller".to_string()).unwrap();

        // 验证总持仓变化
        assert_eq!(
            buyer_final.get_position(&"AAPL".to_string()) - buyer_initial.get_position(&"AAPL".to_string()),
            300
        );
        assert_eq!(
            seller_final.get_position(&"AAPL".to_string()) - seller_initial.get_position(&"AAPL".to_string()),
            -300
        );

        // 验证现金变化
        assert!(buyer_final.cash < buyer_initial.cash);
        assert!(seller_final.cash > seller_initial.cash);
    }

    /// 测试并发安全性(模拟)
    #[test]
    fn test_concurrent_reservations() {
        let clearing_engine = ClearingEngine::new(0.001);
        clearing_engine.create_account("player1".to_string(), 50000.0).unwrap();

        // 尝试多次预留，模拟并发场景
        let mut reservations = Vec::new();
        
        for _ in 0..5 {
            let result = clearing_engine.reserve_for_order(
                &"player1".to_string(),
                &"AAPL".to_string(),
                OrderSide::Buy,
                100,
                150.0,
            );
            
            if let Ok(reservation_id) = result {
                reservations.push(reservation_id);
            }
        }

        // 验证可用现金不会变成负数
        let available_cash = clearing_engine.get_available_cash(&"player1".to_string()).unwrap();
        assert!(available_cash >= 0.0, "Available cash should never be negative");

        // 释放所有预留
        for reservation_id in reservations {
            clearing_engine.release_reservation(reservation_id).unwrap();
        }

        // 验证现金恢复
        let final_cash = clearing_engine.get_available_cash(&"player1".to_string()).unwrap();
        assert_eq!(final_cash, 50000.0);
    }
}


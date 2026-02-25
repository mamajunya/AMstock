use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

/// 订单ID
pub type OrderId = Uuid;

/// 玩家ID
pub type PlayerId = String;

/// 股票代码
pub type Symbol = String;

/// 价格(使用f64表示，单位为货币)
pub type Price = f64;

/// 数量(股票数量)
pub type Quantity = i64;

/// 订单方向
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum OrderSide {
    Buy,
    Sell,
}

/// 订单类型
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum OrderType {
    Market,
    Limit,
    StopLoss,
    TakeProfit,
}

/// 订单状态
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum OrderStatus {
    Active,
    Cancelled,
    Filled,
    PartiallyFilled,
}

/// 订单结构
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Order {
    pub id: OrderId,
    pub player_id: PlayerId,
    pub symbol: Symbol,
    pub side: OrderSide,
    pub order_type: OrderType,
    pub quantity: Quantity,
    pub price: Option<Price>, // None for market orders
    pub status: OrderStatus,
    pub filled_quantity: Quantity,
    pub timestamp: DateTime<Utc>,
    pub is_market_maker: bool,
    pub reservation_id: Option<Uuid>,
}

impl Order {
    pub fn new(
        player_id: PlayerId,
        symbol: Symbol,
        side: OrderSide,
        order_type: OrderType,
        quantity: Quantity,
        price: Option<Price>,
    ) -> Self {
        Self {
            id: Uuid::new_v4(),
            player_id,
            symbol,
            side,
            order_type,
            quantity,
            price,
            status: OrderStatus::Active,
            filled_quantity: 0,
            timestamp: Utc::now(),
            is_market_maker: false,
            reservation_id: None,
        }
    }

    pub fn remaining_quantity(&self) -> Quantity {
        self.quantity - self.filled_quantity
    }
}

/// 交易记录
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Trade {
    pub id: Uuid,
    pub symbol: Symbol,
    pub buyer_id: PlayerId,
    pub seller_id: PlayerId,
    pub buyer_order_id: OrderId,
    pub seller_order_id: OrderId,
    pub base_price: Price,
    pub market_impact: f64,
    pub execution_price: Price,
    pub quantity: Quantity,
    pub timestamp: DateTime<Utc>,
    pub is_maker_buyer: bool, // true if buyer is maker
}

impl Trade {
    pub fn new(
        symbol: Symbol,
        buyer_id: PlayerId,
        seller_id: PlayerId,
        buyer_order_id: OrderId,
        seller_order_id: OrderId,
        base_price: Price,
        market_impact: f64,
        quantity: Quantity,
        is_maker_buyer: bool,
    ) -> Self {
        let execution_price = base_price * (1.0 + market_impact);
        Self {
            id: Uuid::new_v4(),
            symbol,
            buyer_id,
            seller_id,
            buyer_order_id,
            seller_order_id,
            base_price,
            market_impact,
            execution_price,
            quantity,
            timestamp: Utc::now(),
            is_maker_buyer,
        }
    }
}

/// 订单簿快照
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OrderBookSnapshot {
    pub symbol: Symbol,
    pub bids: Vec<PriceLevel>,
    pub asks: Vec<PriceLevel>,
    pub last_price: Option<Price>,
    pub timestamp: DateTime<Utc>,
}

/// 价格层级
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PriceLevel {
    pub price: Price,
    pub quantity: Quantity,
    pub order_count: usize,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_order_creation() {
        let order = Order::new(
            "player1".to_string(),
            "AAPL".to_string(),
            OrderSide::Buy,
            OrderType::Limit,
            100,
            Some(150.0),
        );

        assert_eq!(order.player_id, "player1");
        assert_eq!(order.symbol, "AAPL");
        assert_eq!(order.side, OrderSide::Buy);
        assert_eq!(order.quantity, 100);
        assert_eq!(order.price, Some(150.0));
        assert_eq!(order.status, OrderStatus::Active);
        assert_eq!(order.filled_quantity, 0);
        assert_eq!(order.remaining_quantity(), 100);
    }

    #[test]
    fn test_order_remaining_quantity() {
        let mut order = Order::new(
            "player1".to_string(),
            "AAPL".to_string(),
            OrderSide::Buy,
            OrderType::Limit,
            100,
            Some(150.0),
        );

        order.filled_quantity = 30;
        assert_eq!(order.remaining_quantity(), 70);

        order.filled_quantity = 100;
        assert_eq!(order.remaining_quantity(), 0);
    }

    #[test]
    fn test_trade_creation() {
        let buyer_id = "buyer1".to_string();
        let seller_id = "seller1".to_string();
        let buyer_order_id = Uuid::new_v4();
        let seller_order_id = Uuid::new_v4();

        let trade = Trade::new(
            "AAPL".to_string(),
            buyer_id.clone(),
            seller_id.clone(),
            buyer_order_id,
            seller_order_id,
            150.0,
            0.001, // 0.1% market impact
            100,
            false,
        );

        assert_eq!(trade.symbol, "AAPL");
        assert_eq!(trade.buyer_id, buyer_id);
        assert_eq!(trade.seller_id, seller_id);
        assert_eq!(trade.base_price, 150.0);
        assert_eq!(trade.market_impact, 0.001);
        assert_eq!(trade.execution_price, 150.0 * 1.001);
        assert_eq!(trade.quantity, 100);
    }

    #[test]
    fn test_order_serialization() {
        let order = Order::new(
            "player1".to_string(),
            "AAPL".to_string(),
            OrderSide::Buy,
            OrderType::Limit,
            100,
            Some(150.0),
        );

        let json = serde_json::to_string(&order).unwrap();
        let deserialized: Order = serde_json::from_str(&json).unwrap();

        assert_eq!(order.id, deserialized.id);
        assert_eq!(order.player_id, deserialized.player_id);
        assert_eq!(order.symbol, deserialized.symbol);
        assert_eq!(order.quantity, deserialized.quantity);
    }

    #[test]
    fn test_trade_serialization() {
        let trade = Trade::new(
            "AAPL".to_string(),
            "buyer1".to_string(),
            "seller1".to_string(),
            Uuid::new_v4(),
            Uuid::new_v4(),
            150.0,
            0.001,
            100,
            false,
        );

        let json = serde_json::to_string(&trade).unwrap();
        let deserialized: Trade = serde_json::from_str(&json).unwrap();

        assert_eq!(trade.id, deserialized.id);
        assert_eq!(trade.symbol, deserialized.symbol);
        assert_eq!(trade.execution_price, deserialized.execution_price);
    }
}

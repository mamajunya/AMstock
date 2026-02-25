use serde::{Deserialize, Serialize};
use uuid::Uuid;

/// 预留ID
pub type ReservationId = Uuid;

/// 玩家ID
pub type PlayerId = String;

/// 股票代码
pub type Symbol = String;

/// 订单方向
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum OrderSide {
    Buy,
    Sell,
}

/// 清算错误
#[derive(Debug, thiserror::Error)]
pub enum ClearError {
    #[error("Insufficient cash")]
    InsufficientCash,
    
    #[error("Insufficient position")]
    InsufficientPosition,
    
    #[error("Reservation not found")]
    ReservationNotFound,
}

/// 预留类型
#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum ReservationType {
    Cash { amount: f64 },
    Position { symbol: Symbol, quantity: i64 },
}

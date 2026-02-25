use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

/// 事件ID
pub type EventId = Uuid;

/// 序列号
pub type SequenceNumber = u64;

/// 事件类型
#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum EventType {
    OrderSubmitted,
    OrderCancelled,
    TradeSettled,
    MacroChange,
    CompanyUpdate,
}

/// 事件
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Event {
    pub id: EventId,
    pub sequence_number: SequenceNumber,
    pub event_type: EventType,
    pub timestamp: DateTime<Utc>,
    pub data: serde_json::Value,
}

use crate::types::{Event, EventType, SequenceNumber};
use anyhow::Result;
use chrono::Utc;
use std::collections::HashMap;
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Arc, RwLock};
use tokio::sync::broadcast;
use uuid::Uuid;

/// 事件订阅者回调
pub type EventSubscriber = broadcast::Sender<Event>;

/// 事件序列器 - 全局序列号分配和事件日志
///
/// 设计修正 20: 全局事件序列器
/// - 原子操作分配全局唯一序列号
/// - append-only事件日志
/// - 事件广播给所有订阅者
pub struct EventSequencer {
    /// 全局序列号计数器(原子操作)
    sequence_number: Arc<AtomicU64>,

    /// 事件日志(append-only)
    event_log: Arc<RwLock<Vec<Event>>>,

    /// 事件广播通道
    broadcaster: broadcast::Sender<Event>,

    /// 订阅者映射(用于管理)
    subscribers: Arc<RwLock<HashMap<String, broadcast::Receiver<Event>>>>,
}

impl EventSequencer {
    /// 创建新的事件序列器
    ///
    /// # Arguments
    /// * `channel_capacity` - 广播通道容量
    pub fn new(channel_capacity: usize) -> Self {
        let (broadcaster, _) = broadcast::channel(channel_capacity);

        Self {
            sequence_number: Arc::new(AtomicU64::new(0)),
            event_log: Arc::new(RwLock::new(Vec::new())),
            broadcaster,
            subscribers: Arc::new(RwLock::new(HashMap::new())),
        }
    }

    /// 发布事件 - 分配序列号、记录日志、广播
    ///
    /// # Arguments
    /// * `event_type` - 事件类型
    /// * `data` - 事件数据
    ///
    /// # Returns
    /// 带序列号的事件
    pub fn publish_event(
        &self,
        event_type: EventType,
        data: serde_json::Value,
    ) -> Result<Event> {
        // 原子操作分配全局唯一序列号
        let seq = self.sequence_number.fetch_add(1, Ordering::SeqCst);

        let event = Event {
            id: Uuid::new_v4(),
            sequence_number: seq,
            event_type,
            timestamp: Utc::now(),
            data,
        };

        // 写入append-only事件日志
        {
            let mut log = self.event_log.write().unwrap();
            log.push(event.clone());
        }

        // 广播给所有订阅者(忽略发送失败 - 订阅者可能已断开)
        let _ = self.broadcaster.send(event.clone());

        Ok(event)
    }

    /// 订阅事件流
    ///
    /// # Arguments
    /// * `subscriber_id` - 订阅者ID
    ///
    /// # Returns
    /// 事件接收器
    pub fn subscribe(&self, subscriber_id: String) -> broadcast::Receiver<Event> {
        let receiver = self.broadcaster.subscribe();

        // 记录订阅者
        let mut subscribers = self.subscribers.write().unwrap();
        subscribers.insert(subscriber_id, self.broadcaster.subscribe());

        receiver
    }

    /// 取消订阅
    ///
    /// # Arguments
    /// * `subscriber_id` - 订阅者ID
    pub fn unsubscribe(&self, subscriber_id: &str) {
        let mut subscribers = self.subscribers.write().unwrap();
        subscribers.remove(subscriber_id);
    }

    /// 获取事件日志(用于重放)
    ///
    /// # Returns
    /// 所有事件的副本
    pub fn get_event_log(&self) -> Vec<Event> {
        let log = self.event_log.read().unwrap();
        log.clone()
    }

    /// 获取指定序列号范围的事件
    ///
    /// # Arguments
    /// * `from_seq` - 起始序列号(包含)
    /// * `to_seq` - 结束序列号(包含)
    ///
    /// # Returns
    /// 指定范围的事件
    pub fn get_events_range(&self, from_seq: SequenceNumber, to_seq: SequenceNumber) -> Vec<Event> {
        let log = self.event_log.read().unwrap();
        log.iter()
            .filter(|e| e.sequence_number >= from_seq && e.sequence_number <= to_seq)
            .cloned()
            .collect()
    }

    /// 获取当前序列号
    pub fn current_sequence(&self) -> SequenceNumber {
        self.sequence_number.load(Ordering::SeqCst)
    }

    /// 获取事件日志大小
    pub fn log_size(&self) -> usize {
        let log = self.event_log.read().unwrap();
        log.len()
    }

    /// 清空事件日志(仅用于测试)
    #[cfg(test)]
    pub fn clear_log(&self) {
        let mut log = self.event_log.write().unwrap();
        log.clear();
        self.sequence_number.store(0, Ordering::SeqCst);
    }
}

impl Clone for EventSequencer {
    fn clone(&self) -> Self {
        Self {
            sequence_number: Arc::clone(&self.sequence_number),
            event_log: Arc::clone(&self.event_log),
            broadcaster: self.broadcaster.clone(),
            subscribers: Arc::clone(&self.subscribers),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn test_create_sequencer() {
        let sequencer = EventSequencer::new(100);
        assert_eq!(sequencer.current_sequence(), 0);
        assert_eq!(sequencer.log_size(), 0);
    }

    #[test]
    fn test_publish_event() {
        let sequencer = EventSequencer::new(100);

        let event = sequencer
            .publish_event(EventType::OrderSubmitted, json!({"order_id": "123"}))
            .unwrap();

        assert_eq!(event.sequence_number, 0);
        assert_eq!(sequencer.current_sequence(), 1);
        assert_eq!(sequencer.log_size(), 1);
    }

    #[test]
    fn test_sequence_number_increment() {
        let sequencer = EventSequencer::new(100);

        for i in 0..10 {
            let event = sequencer
                .publish_event(EventType::TradeSettled, json!({"trade_id": i}))
                .unwrap();
            assert_eq!(event.sequence_number, i);
        }

        assert_eq!(sequencer.current_sequence(), 10);
        assert_eq!(sequencer.log_size(), 10);
    }

    #[tokio::test]
    async fn test_subscribe_and_receive() {
        let sequencer = EventSequencer::new(100);
        let mut receiver = sequencer.subscribe("test_subscriber".to_string());

        // 发布事件
        let published = sequencer
            .publish_event(EventType::OrderSubmitted, json!({"order_id": "123"}))
            .unwrap();

        // 订阅者应该收到事件
        let received = receiver.recv().await.unwrap();
        assert_eq!(received.sequence_number, published.sequence_number);
        assert_eq!(received.id, published.id);
    }

    #[tokio::test]
    async fn test_multiple_subscribers() {
        let sequencer = EventSequencer::new(100);
        let mut receiver1 = sequencer.subscribe("subscriber1".to_string());
        let mut receiver2 = sequencer.subscribe("subscriber2".to_string());

        // 发布事件
        sequencer
            .publish_event(EventType::TradeSettled, json!({"trade_id": "456"}))
            .unwrap();

        // 两个订阅者都应该收到
        let event1 = receiver1.recv().await.unwrap();
        let event2 = receiver2.recv().await.unwrap();

        assert_eq!(event1.sequence_number, event2.sequence_number);
        assert_eq!(event1.id, event2.id);
    }

    #[test]
    fn test_get_event_log() {
        let sequencer = EventSequencer::new(100);

        // 发布多个事件
        for i in 0..5 {
            sequencer
                .publish_event(EventType::OrderSubmitted, json!({"order_id": i}))
                .unwrap();
        }

        let log = sequencer.get_event_log();
        assert_eq!(log.len(), 5);

        // 验证序列号顺序
        for (i, event) in log.iter().enumerate() {
            assert_eq!(event.sequence_number, i as u64);
        }
    }

    #[test]
    fn test_get_events_range() {
        let sequencer = EventSequencer::new(100);

        // 发布10个事件
        for i in 0..10 {
            sequencer
                .publish_event(EventType::TradeSettled, json!({"trade_id": i}))
                .unwrap();
        }

        // 获取序列号3-7的事件
        let events = sequencer.get_events_range(3, 7);
        assert_eq!(events.len(), 5);
        assert_eq!(events[0].sequence_number, 3);
        assert_eq!(events[4].sequence_number, 7);
    }

    #[tokio::test]
    async fn test_unsubscribe() {
        let sequencer = EventSequencer::new(100);
        let mut receiver = sequencer.subscribe("test_subscriber".to_string());

        // 取消订阅
        sequencer.unsubscribe("test_subscriber");

        // 发布事件
        sequencer
            .publish_event(EventType::OrderSubmitted, json!({"order_id": "123"}))
            .unwrap();

        // 订阅者仍然可以收到(因为channel还在)
        let received = receiver.recv().await.unwrap();
        assert_eq!(received.sequence_number, 0);
    }

    #[test]
    fn test_concurrent_publish() {
        use std::thread;

        let sequencer = Arc::new(EventSequencer::new(1000));
        let mut handles = vec![];

        // 10个线程并发发布事件
        for _ in 0..10 {
            let seq = Arc::clone(&sequencer);
            let handle = thread::spawn(move || {
                for i in 0..100 {
                    seq.publish_event(EventType::TradeSettled, json!({"trade_id": i}))
                        .unwrap();
                }
            });
            handles.push(handle);
        }

        for handle in handles {
            handle.join().unwrap();
        }

        // 应该有1000个事件
        assert_eq!(sequencer.log_size(), 1000);
        assert_eq!(sequencer.current_sequence(), 1000);

        // 验证序列号唯一性
        let log = sequencer.get_event_log();
        let mut seq_numbers: Vec<u64> = log.iter().map(|e| e.sequence_number).collect();
        seq_numbers.sort();
        for (i, seq) in seq_numbers.iter().enumerate() {
            assert_eq!(*seq, i as u64);
        }
    }
}

#[cfg(test)]
mod proptests {
    use super::*;
    use proptest::prelude::*;
    use serde_json::json;

    /// 属性 44: 事件日志可重放
    ///
    /// 对于任意事件日志，重放所有事件应该能够恢复到崩溃前的系统状态
    ///
    /// 验证: 设计修正 8, 20
    ///
    /// 测试策略:
    /// 1. 发布一系列随机事件
    /// 2. 获取事件日志
    /// 3. 验证日志完整性和顺序性
    /// 4. 验证可以通过日志恢复所有事件信息
    #[test]
    fn prop_event_log_replayable() {
        proptest!(|(
            event_types in prop::collection::vec(
                prop_oneof![
                    Just(EventType::OrderSubmitted),
                    Just(EventType::OrderCancelled),
                    Just(EventType::TradeSettled),
                    Just(EventType::MacroChange),
                    Just(EventType::CompanyUpdate),
                ],
                1..100
            )
        )| {
            let sequencer = EventSequencer::new(1000);
            let num_events = event_types.len();

            // 发布一系列事件
            let mut published_events = Vec::new();
            for (i, event_type) in event_types.iter().enumerate() {
                let event = sequencer
                    .publish_event(event_type.clone(), json!({"index": i}))
                    .unwrap();
                published_events.push(event);
            }

            // 获取事件日志
            let event_log = sequencer.get_event_log();

            // 验证日志完整性
            prop_assert_eq!(event_log.len(), num_events);

            // 验证序列号连续性
            for (i, event) in event_log.iter().enumerate() {
                prop_assert_eq!(event.sequence_number, i as u64);
            }

            // 验证事件内容可恢复
            for (i, event) in event_log.iter().enumerate() {
                let expected_data = json!({"index": i});
                prop_assert_eq!(&event.data, &expected_data);
            }

            // 验证可以通过序列号范围查询
            if num_events > 1 {
                let mid = num_events / 2;
                let range_events = sequencer.get_events_range(0, mid as u64);
                prop_assert_eq!(range_events.len(), mid + 1);
                
                // 验证范围查询的正确性
                for (i, event) in range_events.iter().enumerate() {
                    prop_assert_eq!(event.sequence_number, i as u64);
                }
            }
        });
    }

    /// 属性 44 扩展: 序列号全局唯一性
    ///
    /// 在并发环境下，所有事件的序列号必须唯一且连续
    ///
    /// 验证: 设计修正 20
    #[test]
    fn prop_sequence_number_uniqueness() {
        proptest!(|(
            num_threads in 2usize..10,
            events_per_thread in 10usize..100,
        )| {
            use std::thread;

            let sequencer = Arc::new(EventSequencer::new(10000));
            let mut handles = vec![];

            // 多线程并发发布事件
            for _ in 0..num_threads {
                let seq = Arc::clone(&sequencer);
                let handle = thread::spawn(move || {
                    for i in 0..events_per_thread {
                        seq.publish_event(EventType::TradeSettled, json!({"trade_id": i}))
                            .unwrap();
                    }
                });
                handles.push(handle);
            }

            for handle in handles {
                handle.join().unwrap();
            }

            let total_events = num_threads * events_per_thread;
            prop_assert_eq!(sequencer.log_size(), total_events);
            prop_assert_eq!(sequencer.current_sequence() as usize, total_events);

            // 验证序列号唯一性和连续性
            let log = sequencer.get_event_log();
            let mut seq_numbers: Vec<u64> = log.iter().map(|e| e.sequence_number).collect();
            seq_numbers.sort();

            for (i, seq) in seq_numbers.iter().enumerate() {
                prop_assert_eq!(*seq, i as u64, "序列号不连续或重复");
            }
        });
    }

    /// 属性 44 扩展: 事件顺序保证
    ///
    /// 订阅者接收到的事件顺序必须与发布顺序一致
    ///
    /// 验证: 设计修正 20
    #[tokio::test]
    async fn prop_event_order_guarantee() {
        proptest!(|(
            num_events in 10usize..100,
        )| {
            let sequencer = EventSequencer::new(1000);
            let mut receiver = sequencer.subscribe("test".to_string());

            // 发布一系列事件
            let mut published_seqs = Vec::new();
            for i in 0..num_events {
                let event = sequencer
                    .publish_event(EventType::OrderSubmitted, json!({"index": i}))
                    .unwrap();
                published_seqs.push(event.sequence_number);
            }

            // 接收所有事件
            let mut received_seqs = Vec::new();
            for _ in 0..num_events {
                if let Ok(event) = receiver.try_recv() {
                    received_seqs.push(event.sequence_number);
                }
            }

            // 验证接收顺序与发布顺序一致
            prop_assert_eq!(received_seqs.len(), published_seqs.len());
            for (i, (published, received)) in published_seqs.iter().zip(received_seqs.iter()).enumerate() {
                prop_assert_eq!(*published, *received, "事件{}顺序不一致", i);
            }
        });
    }
}

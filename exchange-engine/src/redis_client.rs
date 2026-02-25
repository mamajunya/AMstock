use anyhow::Result;
use redis::aio::ConnectionManager;
use redis::{AsyncCommands, Client};

/// Redis客户端封装
pub struct RedisClient {
    connection: ConnectionManager,
}

impl RedisClient {
    /// 创建新的Redis客户端
    pub async fn new(redis_url: &str) -> Result<Self> {
        let client = Client::open(redis_url)?;
        let connection = ConnectionManager::new(client).await?;
        Ok(Self { connection })
    }

    /// 设置键值对
    pub async fn set<K, V>(&mut self, key: K, value: V) -> Result<()>
    where
        K: redis::ToRedisArgs + Send + Sync,
        V: redis::ToRedisArgs + Send + Sync,
    {
        self.connection.set::<_, _, ()>(key, value).await?;
        Ok(())
    }

    /// 获取值
    pub async fn get<K>(&mut self, key: K) -> Result<Option<String>>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        let value: Option<String> = self.connection.get(key).await?;
        Ok(value)
    }

    /// 删除键
    pub async fn del<K>(&mut self, key: K) -> Result<()>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        self.connection.del::<_, ()>(key).await?;
        Ok(())
    }

    /// 添加到有序集合
    pub async fn zadd<K, V>(&mut self, key: K, member: V, score: f64) -> Result<()>
    where
        K: redis::ToRedisArgs + Send + Sync,
        V: redis::ToRedisArgs + Send + Sync,
    {
        self.connection.zadd::<_, _, _, ()>(key, member, score).await?;
        Ok(())
    }

    /// 获取有序集合范围(按分数降序)
    pub async fn zrevrange<K>(&mut self, key: K, start: isize, stop: isize) -> Result<Vec<String>>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        let values: Vec<String> = self.connection.zrevrange(key, start, stop).await?;
        Ok(values)
    }

    /// 获取有序集合范围(按分数升序)
    pub async fn zrange<K>(&mut self, key: K, start: isize, stop: isize) -> Result<Vec<String>>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        let values: Vec<String> = self.connection.zrange(key, start, stop).await?;
        Ok(values)
    }

    /// 从有序集合移除成员
    pub async fn zrem<K, V>(&mut self, key: K, member: V) -> Result<()>
    where
        K: redis::ToRedisArgs + Send + Sync,
        V: redis::ToRedisArgs + Send + Sync,
    {
        self.connection.zrem::<_, _, ()>(key, member).await?;
        Ok(())
    }

    /// 添加到列表右侧
    pub async fn rpush<K, V>(&mut self, key: K, value: V) -> Result<()>
    where
        K: redis::ToRedisArgs + Send + Sync,
        V: redis::ToRedisArgs + Send + Sync,
    {
        self.connection.rpush::<_, _, ()>(key, value).await?;
        Ok(())
    }

    /// 从列表左侧弹出
    pub async fn lpop<K>(&mut self, key: K) -> Result<Option<String>>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        let value: Option<String> = self.connection.lpop(key, None).await?;
        Ok(value)
    }

    /// 获取列表指定索引的元素
    pub async fn lindex<K>(&mut self, key: K, index: isize) -> Result<Option<String>>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        let value: Option<String> = self.connection.lindex(key, index).await?;
        Ok(value)
    }

    /// 获取列表长度
    pub async fn llen<K>(&mut self, key: K) -> Result<usize>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        let len: usize = self.connection.llen(key).await?;
        Ok(len)
    }

    /// 获取列表范围
    pub async fn lrange<K>(&mut self, key: K, start: isize, stop: isize) -> Result<Vec<String>>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        let values: Vec<String> = self.connection.lrange(key, start, stop).await?;
        Ok(values)
    }

    /// 从列表中移除元素
    pub async fn lrem<K, V>(&mut self, key: K, count: isize, value: V) -> Result<()>
    where
        K: redis::ToRedisArgs + Send + Sync,
        V: redis::ToRedisArgs + Send + Sync,
    {
        self.connection.lrem::<_, _, ()>(key, count, value).await?;
        Ok(())
    }

    /// 检查键是否存在
    pub async fn exists<K>(&mut self, key: K) -> Result<bool>
    where
        K: redis::ToRedisArgs + Send + Sync,
    {
        let exists: bool = self.connection.exists(key).await?;
        Ok(exists)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    // 注意：这些测试需要运行的Redis实例
    // 在CI/CD环境中，应该使用Docker容器或mock

    #[tokio::test]
    #[ignore] // 默认忽略，需要Redis实例时手动运行
    async fn test_redis_set_get() {
        let mut client = RedisClient::new("redis://127.0.0.1/")
            .await
            .expect("Failed to connect to Redis");

        client
            .set("test_key", "test_value")
            .await
            .expect("Failed to set value");

        let value = client
            .get("test_key")
            .await
            .expect("Failed to get value");

        assert_eq!(value, Some("test_value".to_string()));

        client.del("test_key").await.expect("Failed to delete key");
    }

    #[tokio::test]
    #[ignore]
    async fn test_redis_zadd_zrevrange() {
        let mut client = RedisClient::new("redis://127.0.0.1/")
            .await
            .expect("Failed to connect to Redis");

        let key = "test_zset";

        client
            .zadd(key, "member1", 1.0)
            .await
            .expect("Failed to add to zset");
        client
            .zadd(key, "member2", 2.0)
            .await
            .expect("Failed to add to zset");
        client
            .zadd(key, "member3", 3.0)
            .await
            .expect("Failed to add to zset");

        let values = client
            .zrevrange(key, 0, -1)
            .await
            .expect("Failed to get zset range");

        assert_eq!(values, vec!["member3", "member2", "member1"]);

        client.del(key).await.expect("Failed to delete key");
    }

    #[tokio::test]
    #[ignore]
    async fn test_redis_list_operations() {
        let mut client = RedisClient::new("redis://127.0.0.1/")
            .await
            .expect("Failed to connect to Redis");

        let key = "test_list";

        client
            .rpush(key, "item1")
            .await
            .expect("Failed to push to list");
        client
            .rpush(key, "item2")
            .await
            .expect("Failed to push to list");

        let len = client.llen(key).await.expect("Failed to get list length");
        assert_eq!(len, 2);

        let item = client.lpop(key).await.expect("Failed to pop from list");
        assert_eq!(item, Some("item1".to_string()));

        client.del(key).await.expect("Failed to delete key");
    }
}

use anyhow::Result;
use clickhouse::Client;

/// ClickHouse客户端封装
pub struct ClickHouseClient {
    client: Client,
}

impl ClickHouseClient {
    /// 创建新的ClickHouse客户端
    pub fn new(url: &str) -> Self {
        let client = Client::default().with_url(url);
        Self { client }
    }

    /// 执行查询
    pub async fn query(&self, sql: &str) -> Result<()> {
        self.client.query(sql).execute().await?;
        Ok(())
    }

    /// 插入数据
    pub async fn insert<T>(&self, table: &str) -> clickhouse::insert::Insert<T>
    where
        T: clickhouse::Row,
    {
        self.client.insert(table).unwrap()
    }

    /// 创建表
    pub async fn create_tables(&self) -> Result<()> {
        // 创建历史价格表
        self.query(
            "CREATE TABLE IF NOT EXISTS historical_prices (
                symbol String,
                timestamp DateTime64(3),
                open Float64,
                high Float64,
                low Float64,
                close Float64,
                volume UInt64
            ) ENGINE = MergeTree()
            ORDER BY (symbol, timestamp)",
        )
        .await?;

        // 创建交易记录表
        self.query(
            "CREATE TABLE IF NOT EXISTS trades (
                id String,
                symbol String,
                buyer_id String,
                seller_id String,
                buyer_order_id String,
                seller_order_id String,
                base_price Float64,
                market_impact Float64,
                execution_price Float64,
                quantity Int64,
                timestamp DateTime64(3),
                is_maker_buyer UInt8
            ) ENGINE = MergeTree()
            ORDER BY (symbol, timestamp)",
        )
        .await?;

        // 创建财报数据表
        self.query(
            "CREATE TABLE IF NOT EXISTS earnings_reports (
                symbol String,
                timestamp DateTime64(3),
                revenue Float64,
                profit Float64,
                eps Float64,
                expected_eps Float64
            ) ENGINE = MergeTree()
            ORDER BY (symbol, timestamp)",
        )
        .await?;

        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    #[ignore] // 默认忽略，需要ClickHouse实例时手动运行
    async fn test_clickhouse_connection() {
        let client = ClickHouseClient::new("http://localhost:8123");

        // 测试创建表
        client
            .create_tables()
            .await
            .expect("Failed to create tables");
    }

    #[tokio::test]
    #[ignore]
    async fn test_clickhouse_query() {
        let client = ClickHouseClient::new("http://localhost:8123");

        // 测试简单查询
        client
            .query("SELECT 1")
            .await
            .expect("Failed to execute query");
    }
}

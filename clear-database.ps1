# 清空ClickHouse数据库
Write-Host "=== 清空数据库 ===" -ForegroundColor Cyan

# 清空K线数据
Write-Host "清空K线数据..." -ForegroundColor Yellow
docker-compose exec -T clickhouse clickhouse-client --query "TRUNCATE TABLE IF EXISTS amstock.kline_data"

# 清空新闻事件
Write-Host "清空新闻事件..." -ForegroundColor Yellow
docker-compose exec -T clickhouse clickhouse-client --query "TRUNCATE TABLE IF EXISTS amstock.news_events"

# 清空AI决策
Write-Host "清空AI决策..." -ForegroundColor Yellow
docker-compose exec -T clickhouse clickhouse-client --query "TRUNCATE TABLE IF EXISTS amstock.ai_decisions"

# 清空基金更新
Write-Host "清空基金更新..." -ForegroundColor Yellow
docker-compose exec -T clickhouse clickhouse-client --query "TRUNCATE TABLE IF EXISTS amstock.fund_updates"

# 清空价格更新
Write-Host "清空价格更新..." -ForegroundColor Yellow
docker-compose exec -T clickhouse clickhouse-client --query "TRUNCATE TABLE IF EXISTS amstock.price_updates"

Write-Host ""
Write-Host "数据库已清空!" -ForegroundColor Green
Write-Host "重启gateway和ai-service以重新初始化..." -ForegroundColor Cyan

docker-compose restart ai-service gateway

Write-Host ""
Write-Host "完成! 时间已与现实对齐" -ForegroundColor Green

# AMstock 游戏启动脚本
# 用于快速启动所有服务

Write-Host "=== AMstock 游戏启动脚本 ===" -ForegroundColor Cyan
Write-Host ""

# 检查 Docker 是否运行
Write-Host "检查 Docker..." -ForegroundColor Yellow
$dockerRunning = docker info 2>&1 | Select-String "Server Version"
if (-not $dockerRunning) {
    Write-Host "错误: Docker 未运行。请先启动 Docker Desktop。" -ForegroundColor Red
    exit 1
}
Write-Host "✓ Docker 正在运行" -ForegroundColor Green
Write-Host ""

# 启动数据库
Write-Host "启动数据库服务..." -ForegroundColor Yellow
docker-compose up -d
if ($LASTEXITCODE -ne 0) {
    Write-Host "错误: 无法启动数据库服务" -ForegroundColor Red
    exit 1
}
Write-Host "✓ 数据库服务已启动" -ForegroundColor Green
Write-Host ""

# 等待数据库就绪
Write-Host "等待数据库就绪..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# 检查 Redis
Write-Host "检查 Redis..." -ForegroundColor Yellow
$redisReady = docker-compose exec -T redis redis-cli ping 2>&1
if ($redisReady -match "PONG") {
    Write-Host "✓ Redis 就绪" -ForegroundColor Green
} else {
    Write-Host "⚠ Redis 可能未就绪" -ForegroundColor Yellow
}

# 检查 ClickHouse
Write-Host "检查 ClickHouse..." -ForegroundColor Yellow
try {
    $clickhouseReady = Invoke-WebRequest -Uri "http://localhost:8123/ping" -UseBasicParsing -TimeoutSec 2
    if ($clickhouseReady.StatusCode -eq 200) {
        Write-Host "✓ ClickHouse 就绪" -ForegroundColor Green
    }
} catch {
    Write-Host "⚠ ClickHouse 可能未就绪" -ForegroundColor Yellow
}

# 检查 Qdrant
Write-Host "检查 Qdrant..." -ForegroundColor Yellow
try {
    $qdrantReady = Invoke-WebRequest -Uri "http://localhost:6333/health" -UseBasicParsing -TimeoutSec 2
    if ($qdrantReady.StatusCode -eq 200) {
        Write-Host "✓ Qdrant 就绪" -ForegroundColor Green
    }
} catch {
    Write-Host "⚠ Qdrant 可能未就绪" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "=== 数据库服务状态 ===" -ForegroundColor Cyan
docker-compose ps

Write-Host ""
Write-Host "=== 服务访问地址 ===" -ForegroundColor Cyan
Write-Host "Redis:       localhost:6379" -ForegroundColor White
Write-Host "ClickHouse:  http://localhost:8123" -ForegroundColor White
Write-Host "Qdrant:      http://localhost:6333" -ForegroundColor White
Write-Host ""

# 询问是否启动 Rust 服务
Write-Host "是否启动 Rust gRPC 服务器? (y/n)" -ForegroundColor Yellow
$startRust = Read-Host
if ($startRust -eq "y" -or $startRust -eq "Y") {
    Write-Host "启动 Rust 服务器..." -ForegroundColor Yellow
    Write-Host "注意: 需要先安装 protoc 编译器" -ForegroundColor Yellow
    Write-Host ""
    cargo run --bin server
}

Write-Host ""
Write-Host "=== 启动完成 ===" -ForegroundColor Green
Write-Host "使用 'docker-compose logs -f' 查看日志" -ForegroundColor White
Write-Host "使用 'docker-compose down' 停止服务" -ForegroundColor White
Write-Host ""

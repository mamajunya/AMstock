# AMstock 游戏停止脚本
# 用于停止所有服务

Write-Host "=== AMstock 游戏停止脚本 ===" -ForegroundColor Cyan
Write-Host ""

Write-Host "停止所有服务..." -ForegroundColor Yellow
docker-compose down

if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ 所有服务已停止" -ForegroundColor Green
} else {
    Write-Host "错误: 停止服务时出错" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "是否删除数据卷? (y/n)" -ForegroundColor Yellow
Write-Host "警告: 这将删除所有数据库数据!" -ForegroundColor Red
$deleteVolumes = Read-Host

if ($deleteVolumes -eq "y" -or $deleteVolumes -eq "Y") {
    Write-Host "删除数据卷..." -ForegroundColor Yellow
    docker-compose down -v
    Write-Host "✓ 数据卷已删除" -ForegroundColor Green
}

Write-Host ""
Write-Host "=== 停止完成 ===" -ForegroundColor Green

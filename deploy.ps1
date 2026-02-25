# AMstock Deployment Script for Windows

Write-Host "🚀 Starting AMstock deployment..." -ForegroundColor Green

# Check if Docker is installed
if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-Host "❌ Docker is not installed. Please install Docker Desktop first." -ForegroundColor Red
    exit 1
}

# Check if Docker Compose is available
if (-not (Get-Command docker-compose -ErrorAction SilentlyContinue)) {
    Write-Host "❌ Docker Compose is not installed. Please install Docker Compose first." -ForegroundColor Red
    exit 1
}

# Create .env file if it doesn't exist
if (-not (Test-Path .env)) {
    Write-Host "📝 Creating .env file..." -ForegroundColor Yellow
    @"
# OpenAI API Key (required for AI features)
OPENAI_API_KEY=your_openai_api_key_here

# Anthropic API Key (optional, for Claude models)
ANTHROPIC_API_KEY=your_anthropic_api_key_here

# Database passwords
CLICKHOUSE_PASSWORD=amstock123
REDIS_PASSWORD=

# Service ports
GATEWAY_PORT=8080
CLIENT_PORT=3000
AI_SERVICE_PORT=8000
"@ | Out-File -FilePath .env -Encoding UTF8
    Write-Host "⚠️  Please edit .env file and add your API keys" -ForegroundColor Yellow
    exit 1
}

# Build all services
Write-Host "🔨 Building services..." -ForegroundColor Cyan
docker-compose build

# Start services
Write-Host "🚀 Starting services..." -ForegroundColor Cyan
docker-compose up -d

# Wait for services to be ready
Write-Host "⏳ Waiting for services to be ready..." -ForegroundColor Yellow
Start-Sleep -Seconds 10

# Check service health
Write-Host "🏥 Checking service health..." -ForegroundColor Cyan
docker-compose ps

Write-Host ""
Write-Host "✅ Deployment complete!" -ForegroundColor Green
Write-Host ""
Write-Host "📊 Service URLs:" -ForegroundColor Cyan
Write-Host "  - Client:      http://localhost:3000"
Write-Host "  - Gateway:     http://localhost:8080"
Write-Host "  - AI Service:  http://localhost:8000"
Write-Host "  - Redis:       localhost:6379"
Write-Host "  - ClickHouse:  http://localhost:8123"
Write-Host "  - Qdrant:      http://localhost:6333"
Write-Host ""
Write-Host "📝 View logs:" -ForegroundColor Cyan
Write-Host "  docker-compose logs -f [service-name]"
Write-Host ""
Write-Host "🛑 Stop services:" -ForegroundColor Cyan
Write-Host "  docker-compose down"
Write-Host ""

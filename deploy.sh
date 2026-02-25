#!/bin/bash

# AMstock Deployment Script

set -e

echo "🚀 Starting AMstock deployment..."

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

# Create .env file if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating .env file..."
    cat > .env << EOF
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
EOF
    echo "⚠️  Please edit .env file and add your API keys"
    exit 1
fi

# Build all services
echo "🔨 Building services..."
docker-compose build

# Start services
echo "🚀 Starting services..."
docker-compose up -d

# Wait for services to be healthy
echo "⏳ Waiting for services to be ready..."
sleep 10

# Check service health
echo "🏥 Checking service health..."
docker-compose ps

echo ""
echo "✅ Deployment complete!"
echo ""
echo "📊 Service URLs:"
echo "  - Client:      http://localhost:3000"
echo "  - Gateway:     http://localhost:8080"
echo "  - AI Service:  http://localhost:8000"
echo "  - Redis:       localhost:6379"
echo "  - ClickHouse:  http://localhost:8123"
echo "  - Qdrant:      http://localhost:6333"
echo ""
echo "📝 View logs:"
echo "  docker-compose logs -f [service-name]"
echo ""
echo "🛑 Stop services:"
echo "  docker-compose down"
echo ""

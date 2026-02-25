# AMstock AI Services

Python-based AI and economy services for the AMstock game.

## Components

- **Company Model**: Economic model for companies
- **Economy Engine**: Day/week cycle operations, bankruptcy handling
- **Macro Engine**: Macroeconomic state and policy management
- **Event Engine**: Event generation and modifier application
- **AI Orchestrator**: LLM integration and rate limiting
- **AI Memory**: Vector database for AI agent memory
- **AI Agents**: Specific AI agents (CentralBank, Government, Fund, News, etc.)

## Setup

```bash
# Install dependencies
poetry install

# Run tests
poetry run pytest

# Start service
poetry run uvicorn amstock_ai.main:app --reload
```

## Environment Variables

Create a `.env` file:

```
OPENAI_API_KEY=your_api_key_here
REDIS_URL=redis://localhost:6379
CLICKHOUSE_HOST=localhost
QDRANT_URL=http://localhost:6333
```

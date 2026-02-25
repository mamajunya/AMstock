# AMstock Integration Tests

End-to-end integration tests for the AMstock system.

## Prerequisites

- All services running (via docker-compose)
- Python 3.11+
- pytest
- websockets
- requests

## Installation

```bash
pip install pytest pytest-asyncio websockets requests
```

## Running Tests

### Run all tests
```bash
pytest tests/integration_test.py -v
```

### Run specific test
```bash
pytest tests/integration_test.py::test_order_submission_and_execution -v
```

### Run with coverage
```bash
pytest tests/integration_test.py --cov=. --cov-report=html
```

## Test Scenarios

### 1. Order Submission and Execution
Tests the complete flow:
- Connect to WebSocket
- Submit market order
- Receive trade confirmation
- Verify order execution

### 2. Limit Order Matching
Tests order matching:
- Two clients connect
- One submits sell limit order
- Other submits matching buy order
- Both receive trade notifications

### 3. Market Data Updates
Tests real-time data:
- Connect to WebSocket
- Subscribe to market data
- Receive price updates
- Verify data format

### 4. REST API Health
Tests API endpoints:
- Gateway health check
- AI service health check
- Service availability

### 5. Concurrent Orders
Tests system under load:
- Multiple clients connect
- Submit orders concurrently
- Verify all orders processed
- Check for race conditions

### 6. Order Cancellation
Tests order management:
- Submit limit order
- Cancel order
- Receive cancellation confirmation
- Verify order status

## Expected Results

All tests should pass when:
- All services are running
- Databases are accessible
- WebSocket connections work
- API endpoints respond

## Troubleshooting

### Connection Refused
- Check if services are running: `docker-compose ps`
- Check logs: `docker-compose logs gateway`

### Timeout Errors
- Increase timeout in tests
- Check service performance
- Verify network connectivity

### Test Failures
- Check service logs
- Verify database state
- Ensure clean test environment

## Performance Testing

For load testing, use:

```bash
# Install locust
pip install locust

# Run load test
locust -f tests/load_test.py --host=http://localhost:8080
```

## CI/CD Integration

Add to your CI pipeline:

```yaml
# .github/workflows/test.yml
name: Integration Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Start services
        run: docker-compose up -d
      - name: Wait for services
        run: sleep 30
      - name: Run tests
        run: pytest tests/integration_test.py -v
      - name: Stop services
        run: docker-compose down
```

"""
Integration tests for AMstock system

Tests the complete flow from order submission to execution
"""

import asyncio
import json
import websockets
import pytest
import requests
from typing import Dict, Any


class AMstockClient:
    """Client for testing AMstock system"""
    
    def __init__(self, ws_url: str = "ws://localhost:8080/ws", api_url: str = "http://localhost:8080/api"):
        self.ws_url = ws_url
        self.api_url = api_url
        self.ws = None
        
    async def connect(self):
        """Connect to WebSocket"""
        self.ws = await websockets.connect(self.ws_url)
        
        # Subscribe to channels
        await self.ws.send(json.dumps({
            "type": "subscribe",
            "channels": ["market_data", "trades", "orders"]
        }))
        
    async def disconnect(self):
        """Disconnect from WebSocket"""
        if self.ws:
            await self.ws.close()
            
    async def submit_order(self, order: Dict[str, Any]) -> str:
        """Submit an order"""
        await self.ws.send(json.dumps({
            "type": "submit_order",
            "order": order
        }))
        
        # Wait for order confirmation
        response = await self.ws.recv()
        data = json.loads(response)
        return data.get("order_id")
        
    async def wait_for_trade(self, timeout: float = 5.0) -> Dict[str, Any]:
        """Wait for a trade execution"""
        try:
            response = await asyncio.wait_for(self.ws.recv(), timeout=timeout)
            data = json.loads(response)
            if data.get("type") == "trade":
                return data.get("data")
        except asyncio.TimeoutError:
            return None
            
    def get_market_data(self, symbol: str) -> Dict[str, Any]:
        """Get market data via REST API"""
        response = requests.get(f"{self.api_url}/market/{symbol}")
        return response.json()


@pytest.mark.asyncio
async def test_order_submission_and_execution():
    """Test complete order flow"""
    client = AMstockClient()
    
    try:
        await client.connect()
        
        # Submit a buy order
        order = {
            "symbol": "AAPL",
            "side": "buy",
            "type": "market",
            "quantity": 10
        }
        
        order_id = await client.submit_order(order)
        assert order_id is not None
        
        # Wait for trade execution
        trade = await client.wait_for_trade(timeout=10.0)
        assert trade is not None
        assert trade["symbol"] == "AAPL"
        assert trade["quantity"] == 10
        
    finally:
        await client.disconnect()


@pytest.mark.asyncio
async def test_limit_order_matching():
    """Test limit order matching"""
    client1 = AMstockClient()
    client2 = AMstockClient()
    
    try:
        await client1.connect()
        await client2.connect()
        
        # Client 1 submits a limit sell order
        sell_order = {
            "symbol": "GOOGL",
            "side": "sell",
            "type": "limit",
            "quantity": 5,
            "price": 150.0
        }
        
        await client1.submit_order(sell_order)
        
        # Client 2 submits a matching buy order
        buy_order = {
            "symbol": "GOOGL",
            "side": "buy",
            "type": "limit",
            "quantity": 5,
            "price": 150.0
        }
        
        await client2.submit_order(buy_order)
        
        # Both should receive trade notifications
        trade1 = await client1.wait_for_trade(timeout=10.0)
        trade2 = await client2.wait_for_trade(timeout=10.0)
        
        assert trade1 is not None
        assert trade2 is not None
        assert trade1["price"] == 150.0
        assert trade2["price"] == 150.0
        
    finally:
        await client1.disconnect()
        await client2.disconnect()


@pytest.mark.asyncio
async def test_market_data_updates():
    """Test market data updates"""
    client = AMstockClient()
    
    try:
        await client.connect()
        
        # Wait for market data update
        for _ in range(10):
            response = await client.ws.recv()
            data = json.loads(response)
            
            if data.get("type") == "market_data":
                market_data = data.get("data")
                assert "symbol" in market_data
                assert "price" in market_data
                assert "volume" in market_data
                break
                
    finally:
        await client.disconnect()


def test_rest_api_health():
    """Test REST API health check"""
    response = requests.get("http://localhost:8080/health")
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "healthy"


def test_ai_service_health():
    """Test AI service health"""
    response = requests.get("http://localhost:8000/health")
    assert response.status_code == 200


@pytest.mark.asyncio
async def test_concurrent_orders():
    """Test handling of concurrent orders"""
    clients = [AMstockClient() for _ in range(5)]
    
    try:
        # Connect all clients
        await asyncio.gather(*[client.connect() for client in clients])
        
        # Submit orders concurrently
        orders = [
            {
                "symbol": "MSFT",
                "side": "buy" if i % 2 == 0 else "sell",
                "type": "market",
                "quantity": 10
            }
            for i in range(5)
        ]
        
        order_ids = await asyncio.gather(*[
            client.submit_order(order)
            for client, order in zip(clients, orders)
        ])
        
        # All orders should be submitted successfully
        assert all(order_id is not None for order_id in order_ids)
        
    finally:
        await asyncio.gather(*[client.disconnect() for client in clients])


@pytest.mark.asyncio
async def test_order_cancellation():
    """Test order cancellation"""
    client = AMstockClient()
    
    try:
        await client.connect()
        
        # Submit a limit order
        order = {
            "symbol": "TSLA",
            "side": "buy",
            "type": "limit",
            "quantity": 10,
            "price": 200.0
        }
        
        order_id = await client.submit_order(order)
        
        # Cancel the order
        await client.ws.send(json.dumps({
            "type": "cancel_order",
            "orderId": order_id
        }))
        
        # Wait for cancellation confirmation
        response = await client.ws.recv()
        data = json.loads(response)
        assert data.get("type") == "order_update"
        assert data.get("data", {}).get("status") == "cancelled"
        
    finally:
        await client.disconnect()


if __name__ == "__main__":
    pytest.main([__file__, "-v"])

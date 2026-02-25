# AMstock Client

React-based web client for the AMstock AI-driven financial simulator.

## Features

- Real-time market data display
- Interactive price charts with candlestick visualization
- Order book depth visualization
- Trading interface (market and limit orders)
- Portfolio management
- Position tracking with P&L calculation
- Order history and trade log

## Tech Stack

- React 18
- TypeScript
- Vite (build tool)
- Zustand (state management)
- lightweight-charts (charting library)
- WebSocket (real-time communication)

## Setup

### Prerequisites

- Node.js 18+ 
- npm or yarn

### Installation

```bash
# Install dependencies
npm install

# Copy environment configuration
cp .env.example .env

# Edit .env to configure WebSocket URL if needed
```

### Development

```bash
# Start development server
npm run dev

# The client will be available at http://localhost:5173
```

### Build

```bash
# Build for production
npm run build

# Preview production build
npm run preview
```

### Testing

```bash
# Run tests
npm test
```

## Configuration

Edit `.env` file to configure:

- `VITE_WS_URL`: WebSocket server URL (default: ws://localhost:8080/ws)
- `VITE_API_URL`: REST API base URL (default: http://localhost:8080/api)

## Project Structure

```
client/
├── src/
│   ├── components/       # React components
│   │   ├── Header.tsx    # Top navigation bar
│   │   ├── MarketView.tsx    # Company list
│   │   ├── TradingPanel.tsx  # Chart and order form
│   │   ├── PortfolioView.tsx # Positions and orders
│   │   ├── Chart.tsx     # Price chart
│   │   └── OrderBook.tsx # Order book depth
│   ├── store/            # State management
│   │   └── gameStore.ts  # Zustand store
│   ├── types/            # TypeScript types
│   │   └── index.ts      # Type definitions
│   ├── App.tsx           # Main app component
│   ├── App.css           # App styles
│   └── main.tsx          # Entry point
├── index.html            # HTML template
├── package.json          # Dependencies
├── tsconfig.json         # TypeScript config
├── vite.config.ts        # Vite config
└── README.md             # This file
```

## Components

### Header
Displays game time, player account info, and connection status.

### MarketView
Lists all available companies with real-time prices and changes. Click to select a company for trading.

### TradingPanel
- Price chart with candlestick visualization
- Order book depth display
- Order entry form (buy/sell, market/limit)

### PortfolioView
- Current positions with P&L
- Active orders with cancel functionality
- Recent trade history

## WebSocket Protocol

The client expects the following message types from the server:

### Incoming Messages

```typescript
// Market data update
{
  type: 'market_data',
  data: {
    symbol: string,
    price: number,
    volume: number,
    timestamp: number
  }
}

// Order book update
{
  type: 'order_book',
  data: {
    symbol: string,
    bids: Array<{price: number, quantity: number, orderCount: number}>,
    asks: Array<{price: number, quantity: number, orderCount: number}>,
    timestamp: number
  }
}

// Trade execution
{
  type: 'trade',
  data: {
    id: string,
    symbol: string,
    side: 'buy' | 'sell',
    quantity: number,
    price: number,
    timestamp: number
  }
}

// Order status update
{
  type: 'order_update',
  data: {
    id: string,
    status: 'pending' | 'filled' | 'cancelled' | 'partial'
  }
}

// Account update
{
  type: 'account_update',
  data: {
    playerId: string,
    cash: number,
    portfolioValue: number,
    totalValue: number,
    positions: Array<Position>
  }
}

// Company list
{
  type: 'companies',
  data: Array<Company>
}
```

### Outgoing Messages

```typescript
// Subscribe to channels
{
  type: 'subscribe',
  channels: ['market_data', 'trades', 'orders']
}

// Submit order
{
  type: 'submit_order',
  order: {
    id: string,
    symbol: string,
    side: 'buy' | 'sell',
    type: 'market' | 'limit',
    quantity: number,
    price?: number
  }
}

// Cancel order
{
  type: 'cancel_order',
  orderId: string
}
```

## Development Notes

- The chart component uses sample data for demonstration. In production, it should receive real candlestick data from the WebSocket.
- WebSocket automatically reconnects after 5 seconds if disconnected.
- All prices are displayed with 2 decimal places.
- Order book shows top 10 levels for bids and asks.
- Trade history is limited to the last 100 trades.

## Future Enhancements

- Advanced order types (stop-loss, take-profit)
- Multiple chart timeframes
- Technical indicators
- News feed integration
- AI agent activity monitoring
- Market event notifications
- Performance analytics dashboard

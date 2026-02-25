# 设计文档

## 概述

AMstock是一个多层次的分布式金融模拟系统，核心设计理念是将确定性的经济模型与LLM驱动的智能代理相结合。系统采用事件驱动架构，通过精确的时间刻度调度器协调所有组件的执行。

### 核心设计原则

1. **确定性与随机性分离**: 经济模型(价格计算、内在价值更新)使用确定性公式，AI代理提供随机性和涌现行为
2. **时间分层**: 不同频率的操作运行在不同的时间刻度上，从0.5秒的订单撮合到7200秒的经济周期
3. **AI隔离**: AI只能通过受限的输出接口影响系统，所有输出都经过验证和范围限制
4. **水平扩展**: 房间架构允许多个独立的游戏实例并行运行
5. **内存优先**: 高频数据保存在内存中，历史数据异步持久化

### 系统架构图

```mermaid
graph TB
    Client[玩家客户端] --> Gateway[网关服务器]
    Gateway --> RoomServer[房间服务器]
    
    RoomServer --> ExchangeEngine[交易所引擎]
    RoomServer --> ClearingEngine[清算引擎]
    RoomServer --> RiskEngine[风险引擎]
    RoomServer --> MarketMakerEngine[做市商引擎]
    RoomServer --> MacroEngine[宏观引擎]
    RoomServer --> AIOrchestrator[AI调度器]
    RoomServer --> EventEngine[事件引擎]
    RoomServer --> EconomyEngine[经济引擎]
    RoomServer --> LatencyEngine[延迟引擎]
    
    AIOrchestrator --> AIRateController[AI限流控制器]
    AIRateController --> LLMCluster[LLM集群]
    
    ExchangeEngine --> ClearingEngine
    ClearingEngine --> RiskEngine
    
    ExchangeEngine --> Redis[(Redis)]
    MacroEngine --> Redis
    EconomyEngine --> ClickHouse[(ClickHouse)]
    AIOrchestrator --> VectorDB[(向量数据库)]
    RoomServer --> EventLog[(事件日志)]
    
    TimeScheduler[时间调度器] -.-> ExchangeEngine
    TimeScheduler -.-> MacroEngine
    TimeScheduler -.-> EconomyEngine
    TimeScheduler -.-> AIOrchestrator
    TimeScheduler -.-> MarketMakerEngine
```

## 架构

### 分层架构

系统采用四层架构：

1. **网络层**: Gateway处理WebSocket连接、身份验证、消息路由
2. **房间层**: RoomServer管理独立的游戏实例，协调各个引擎
3. **引擎层**: 专门的引擎处理交易、清算、风险控制、做市、宏观经济、AI调度、事件、公司经济
4. **存储层**: 多种数据库满足不同的性能和持久化需求，加上事件重放日志

### 时间调度器

时间调度器是系统的心跳，负责触发所有定时操作。采用分离的时间倍率以优化游戏体验。

```
TimeScheduler {
  game_start_time: Timestamp
  current_game_time: Timestamp
  
  // 分离的时间倍率
  trade_time_scale: 360      // 交易时间: 10秒 = 1小时
  macro_time_scale: 30       // 宏观时间: 2分钟 = 1小时
  economic_cycle_scale: 10   // 经济周期: 6分钟 = 1小时
  
  tick_handlers: Map<TickType, List<Handler>>
  
  run():
    while true:
      real_elapsed = now() - last_tick
      
      // 不同系统使用不同的时间倍率
      trade_time += real_elapsed * trade_time_scale
      macro_time += real_elapsed * macro_time_scale
      cycle_time += real_elapsed * economic_cycle_scale
      
      trigger_due_handlers()
      sleep(50ms)  // 20 Hz主循环
}
```

### 房间服务器

每个房间是一个独立的游戏世界，拥有自己的市场状态和AI代理。

```
RoomServer {
  room_id: String
  players: Map<PlayerId, PlayerConnection>
  
  exchange_engine: ExchangeEngine
  clearing_engine: ClearingEngine
  risk_engine: RiskEngine
  market_maker_engine: MarketMakerEngine
  macro_engine: MacroEngine
  economy_engine: EconomyEngine
  ai_orchestrator: AIOrchestrator
  event_engine: EventEngine
  latency_engine: LatencyEngine
  time_scheduler: TimeScheduler
  event_log: EventLog
  
  initialize():
    创建所有引擎实例
    加载初始公司和市场数据
    启动时间调度器
    尝试从事件日志恢复状态
    
  broadcast(message):
    for player in players:
      // 应用行情延迟
      latency = latency_engine.get_player_latency(player.id)
      delayed_message = {
        data: message,
        timestamp: now() + latency
      }
      player.send_delayed(delayed_message)
  
  recover_from_crash():
    events = event_log.read_all()
    for event in events:
      replay_event(event)
}
```

## 组件和接口

### 清算引擎

清算引擎负责资金和持仓的预留和结算，防止负资金交易和无限杠杆。

```
ClearingEngine {
  reserved_cash: Map<PlayerId, float>
  reserved_positions: Map<(PlayerId, Symbol), int>
  
  reserve_for_order(order: Order) -> Result<ReservationId, ClearError>:
    player = get_player(order.player_id)
    
    if order.side == BUY:
      // 买单需要预留现金
      // 估算成交价格(考虑滑点和冲击)
      order_book = exchange_engine.get_order_book(order.symbol)
      
      if order.type == MARKET:
        // 市价单：估算最坏情况的成交价
        estimate_fill_price = order_book.estimate_market_order_price(order.quantity, BUY)
      else:
        // 限价单：使用限价
        estimate_fill_price = order.price
      
      // 加入滑点缓冲和手续费
      slippage_buffer = 1.02  // 2%缓冲
      fee_rate = 0.001  // 0.1%手续费
      
      required_cash = estimate_fill_price * order.quantity * slippage_buffer * (1 + fee_rate)
      
      available_cash = player.cash - reserved_cash.get(player.id, 0)
      
      if available_cash < required_cash:
        return Err(INSUFFICIENT_CASH)
      
      reservation_id = generate_reservation_id()
      reserved_cash[player.id] += required_cash
      
      return Ok(reservation_id)
    
    else:  // SELL
      // 卖单需要预留持仓
      position = player.positions.get(order.symbol, 0)
      reserved = reserved_positions.get((player.id, order.symbol), 0)
      available_position = position - reserved
      
      if available_position < order.quantity:
        return Err(INSUFFICIENT_POSITION)
      
      reservation_id = generate_reservation_id()
      reserved_positions[(player.id, order.symbol)] += order.quantity
      
      return Ok(reservation_id)

OrderBook {
  estimate_market_order_price(quantity: int, side: OrderSide) -> float:
    // 估算市价单的平均成交价(考虑深度)
    if side == BUY:
      // 买单吃asks
      remaining = quantity
      total_cost = 0.0
      
      for price_level in asks.sorted_prices():
        available = asks[price_level].total_quantity()
        fill = min(remaining, available)
        total_cost += fill * price_level
        remaining -= fill
        
        if remaining == 0:
          break
      
      if remaining > 0:
        // 流动性不足，使用最后价格+10%作为估算
        return (total_cost + remaining * asks.max_price() * 1.1) / quantity
      
      return total_cost / quantity
    else:
      // 卖单吃bids
      remaining = quantity
      total_revenue = 0.0
      
      for price_level in bids.sorted_prices():
        available = bids[price_level].total_quantity()
        fill = min(remaining, available)
        total_revenue += fill * price_level
        remaining -= fill
        
        if remaining == 0:
          break
      
      if remaining > 0:
        // 流动性不足，使用最后价格-10%作为估算
        return (total_revenue + remaining * bids.min_price() * 0.9) / quantity
      
      return total_revenue / quantity
}
  
  release_reservation(reservation_id: ReservationId):
    // 订单取消时释放预留
    reservation = get_reservation(reservation_id)
    if reservation.type == CASH:
      reserved_cash[reservation.player_id] -= reservation.amount
    else:
      reserved_positions[(reservation.player_id, reservation.symbol)] -= reservation.quantity
  
  settle_trade(trade: Trade):
    // 成交后结算
    buyer = get_player(trade.buyer_id)
    seller = get_player(trade.seller_id)
    
    cost = trade.price * trade.quantity
    
    // 释放预留
    reserved_cash[buyer.id] -= cost
    reserved_positions[(seller.id, trade.symbol)] -= trade.quantity
    
    // 更新实际账户
    buyer.cash -= cost
    buyer.positions[trade.symbol] += trade.quantity
    
    seller.cash += cost
    seller.positions[trade.symbol] -= trade.quantity
    
    // 记录到事件日志
    event_log.append(TradeSettledEvent{trade, timestamp: now()})
}
```

### 风险引擎

风险引擎对所有订单和持仓进行风险检查，防止过度集中和杠杆。

```
RiskEngine {
  config: RiskConfig
  
  check_order_risk(player_id: PlayerId, order: Order) -> Result<(), RiskError>:
    player = get_player(player_id)
    portfolio_value = player.calculate_portfolio_value()
    
    // 1. 单笔订单限制
    order_value = order.quantity * order.price
    if order_value > config.max_order_size:
      return Err(ORDER_TOO_LARGE)
    
    if order_value > portfolio_value * config.max_order_percent:
      return Err(ORDER_EXCEEDS_PORTFOLIO_PERCENT)
    
    // 2. 仓位限制
    if order.side == BUY:
      new_position = player.positions.get(order.symbol, 0) + order.quantity
      position_value = new_position * get_current_price(order.symbol)
      
      if position_value > portfolio_value * config.max_position_percent:
        return Err(POSITION_TOO_CONCENTRATED)
    
    // 3. 行业集中度限制
    sector = get_company(order.symbol).sector
    sector_exposure = calculate_sector_exposure(player, sector)
    
    if order.side == BUY:
      new_sector_exposure = sector_exposure + order_value
      if new_sector_exposure > portfolio_value * config.max_sector_exposure:
        return Err(SECTOR_TOO_CONCENTRATED)
    
    // 4. 杠杆限制
    total_position_value = calculate_total_position_value(player)
    leverage = total_position_value / player.cash
    
    if leverage > config.max_leverage:
      return Err(LEVERAGE_TOO_HIGH)
    
    return Ok(())
  
  check_ai_output_risk(fund: FundAgent, actions: List<FundAction]) -> List<FundAction>:
    // 过滤AI输出中的高风险动作
    filtered_actions = []
    
    for action in actions:
      if check_order_risk(fund.id, action.to_order()).is_ok():
        filtered_actions.append(action)
      else:
        log_warning(f"Filtered risky action from {fund.id}: {action}")
    
    return filtered_actions
}

RiskConfig {
  max_order_size: float = 1000000
  max_order_percent: float = 0.2  // 单笔订单不超过组合20%
  max_position_percent: float = 0.3  // 单只股票不超过组合30%
  max_sector_exposure: float = 0.5  // 单个行业不超过组合50%
  max_leverage: float = 2.0  // 最大2倍杠杆
}
```

### 做市商引擎

做市商引擎提供基础流动性，防止市场死亡。

```
MarketMakerEngine {
  config: MarketMakerConfig
  positions: Map<Symbol, int>
  
  on_micro_tick():
    for symbol in all_symbols:
      provide_liquidity(symbol)
  
  provide_liquidity(symbol: Symbol):
    company = economy_engine.get_company(symbol)
    order_book = exchange_engine.get_order_book(symbol)
    
    // 计算公允价格
    if order_book.has_trades():
      fair_price = order_book.last_price
    else:
      fair_price = company.intrinsic_value
    
    // 计算价差
    volatility = company.volatility
    spread = fair_price * volatility * config.spread_factor
    spread = max(spread, config.min_spread)
    
    bid_price = fair_price - spread / 2
    ask_price = fair_price + spread / 2
    
    // 计算做市数量(基于库存管理)
    current_position = positions.get(symbol, 0)
    target_position = 0  // 做市商目标是零库存
    
    inventory_skew = (current_position - target_position) / config.max_inventory
    
    // 库存过多时，降低买价和卖价以更积极地卖出
    // 库存过少时，提高买价和卖价以更积极地买入
    bid_price *= (1 - inventory_skew * config.skew_factor)
    ask_price *= (1 - inventory_skew * config.skew_factor)
    
    // 提交做市订单
    bid_quantity = calculate_mm_quantity(symbol, BUY)
    ask_quantity = calculate_mm_quantity(symbol, SELL)
    
    // 取消旧的做市订单
    cancel_old_mm_orders(symbol)
    
    // 提交新的做市订单
    if bid_quantity > 0:
      exchange_engine.submit_order(Order{
        player_id: MARKET_MAKER_ID,
        symbol: symbol,
        side: BUY,
        type: LIMIT,
        quantity: bid_quantity,
        price: bid_price,
        is_market_maker: true
      })
    
    if ask_quantity > 0:
      exchange_engine.submit_order(Order{
        player_id: MARKET_MAKER_ID,
        symbol: symbol,
        side: SELL,
        type: LIMIT,
        quantity: ask_quantity,
        price: ask_price,
        is_market_maker: true
      })
  
  calculate_mm_quantity(symbol: Symbol, side: OrderSide) -> int:
    // 基于流动性需求计算做市数量
    order_book = exchange_engine.get_order_book(symbol)
    depth = order_book.get_depth(side)
    
    if depth < config.min_depth:
      return config.base_quantity * 2
    elif depth < config.target_depth:
      return config.base_quantity
    else:
      return 0  // 流动性充足，不需要做市
}

MarketMakerConfig {
  spread_factor: float = 0.02  // 价差为波动率的2%
  min_spread: float = 0.001  // 最小价差0.1%
  skew_factor: float = 0.1  // 库存偏斜因子
  max_inventory: int = 1000  // 最大库存
  base_quantity: int = 100  // 基础做市数量
  min_depth: int = 500  // 最小深度阈值
  target_depth: int = 2000  // 目标深度
}
```

### 延迟引擎

延迟引擎模拟不同参与者的网络延迟，增加真实性。

```
LatencyEngine {
  latency_profiles: Map<PlayerId, LatencyProfile>
  delayed_orders: PriorityQueue<DelayedOrder>
  
  submit_order_with_latency(order: Order) -> OrderId:
    profile = latency_profiles.get(order.player_id)
    latency = sample_latency(profile)
    
    execute_time = now() + latency
    
    delayed_order = DelayedOrder{
      order: order,
      execute_time: execute_time
    }
    
    delayed_orders.push(delayed_order)
    
    // 记录到事件日志
    event_log.append(OrderSubmittedEvent{order, latency, timestamp: now()})
    
    return order.id
  
  process_delayed_orders():
    current_time = now()
    
    while delayed_orders.peek().execute_time <= current_time:
      delayed_order = delayed_orders.pop()
      
      // 实际提交到交易所
      exchange_engine.submit_order_immediate(delayed_order.order)
  
  sample_latency(profile: LatencyProfile) -> Duration:
    // 使用正态分布采样延迟
    base_latency = profile.mean_latency
    jitter = random_normal(0, profile.std_latency)
    
    latency = base_latency + jitter
    latency = max(latency, profile.min_latency)
    
    return latency
}

LatencyProfile {
  mean_latency: Duration
  std_latency: Duration
  min_latency: Duration
}

// 预定义的延迟配置
LATENCY_PROFILES = {
  "retail_player": LatencyProfile{
    mean_latency: 120ms,
    std_latency: 30ms,
    min_latency: 50ms
  },
  "ai_fund": LatencyProfile{
    mean_latency: 20ms,
    std_latency: 5ms,
    min_latency: 10ms
  },
  "hft_ai": LatencyProfile{
    mean_latency: 5ms,
    std_latency: 2ms,
    min_latency: 1ms
  },
  "market_maker": LatencyProfile{
    mean_latency: 2ms,
    std_latency: 1ms,
    min_latency: 1ms
  }
}
```

### 事件日志

事件日志记录所有重要操作，支持崩溃恢复。

```
EventLog {
  log_file: AppendOnlyFile
  
  append(event: Event):
    // 序列化事件
    serialized = serialize_event(event)
    
    // 追加到日志文件
    log_file.append(serialized + "\n")
    log_file.flush()
  
  read_all() -> List<Event>:
    events = []
    for line in log_file.read_lines():
      event = deserialize_event(line)
      events.append(event)
    return events
  
  replay_events(events: List<Event>):
    for event in events:
      match event.type:
        "order_submitted":
          exchange_engine.submit_order(event.order)
        "trade_settled":
          clearing_engine.settle_trade(event.trade)
        "macro_change":
          macro_engine.apply_change(event.change)
        "company_update":
          economy_engine.update_company(event.company_id, event.update)
        // 其他事件类型...
}

Event {
  type: EventType
  timestamp: Timestamp
  data: JSON
}
```

### 交易所引擎

交易所引擎维护所有股票的订单簿并执行撮合。现在集成了清算、风险控制和防wash trading。

```
ExchangeEngine {
  order_books: Map<Symbol, OrderBook>
  trade_history: CircularBuffer<Trade>
  clearing_engine: ClearingEngine
  risk_engine: RiskEngine
  latency_engine: LatencyEngine
  event_log: EventLog
  
  submit_order(order: Order) -> Result<OrderId, OrderError>:
    // 0. 订单速率限制(在最外层)
    if not rate_limiter.check_rate(order.player_id):
      return Err(RATE_LIMIT_EXCEEDED)
    
    // 1. 风险检查
    risk_engine.check_order_risk(order.player_id, order)?
    
    // 2. 预留资金/持仓
    reservation_id = clearing_engine.reserve_for_order(order)?
    
    // 3. 通过延迟引擎提交
    order_id = latency_engine.submit_order_with_latency(order)
    
    // 关联预留ID
    order.reservation_id = reservation_id
    
    // 记录速率
    rate_limiter.record_order(order.player_id)
    
    return Ok(order_id)

RateLimiter {
  order_timestamps: Map<PlayerId, CircularBuffer<Timestamp>>
  max_orders_per_second: int = 10
  
  check_rate(player_id: PlayerId) -> bool:
    timestamps = order_timestamps.get(player_id, [])
    current_time = now()
    
    // 移除1秒前的记录
    recent_orders = [t for t in timestamps if current_time - t < 1.0]
    
    return len(recent_orders) < max_orders_per_second
  
  record_order(player_id: PlayerId):
    if player_id not in order_timestamps:
      order_timestamps[player_id] = CircularBuffer(max_size=20)
    
    order_timestamps[player_id].append(now())
}
  
  submit_order_immediate(order: Order):
    // 由延迟引擎调用，直接提交到订单簿
    validate_order(order)
    book = order_books[order.symbol]
    order_id = generate_order_id()
    
    if order.type == MARKET:
      trades = book.match_market_order(order)
      execute_trades(trades)
    else:
      book.add_order(order_id, order)
      trades = book.match_limit_orders()
      execute_trades(trades)
  
  execute_trades(trades: List<Trade>):
    for trade in trades:
      // 防止wash trading
      if trade.buyer_id == trade.seller_id:
        log_warning(f"Blocked wash trade: {trade}")
        continue
      
      // 检查是否同一所有者(玩家控制的多个AI)
      if same_owner(trade.buyer_id, trade.seller_id):
        log_warning(f"Blocked same-owner trade: {trade}")
        continue
      
      // 结算交易
      clearing_engine.settle_trade(trade)
      
      // 记录交易
      trade_history.append(trade)
      
      // 广播成交信息
      broadcast_trade(trade)
  
  cancel_order(order_id: OrderId):
    book = find_order_book(order_id)
    order = book.get_order(order_id)
    
    // 释放预留
    clearing_engine.release_reservation(order.reservation_id)
    
    book.remove_order(order_id)
    
    // 记录到事件日志
    event_log.append(OrderCancelledEvent{order_id, timestamp: now()})
  
  on_micro_tick():
    // 处理延迟订单
    latency_engine.process_delayed_orders()
    
    // 更新价格
    for symbol, book in order_books:
      update_price(symbol, book)
      broadcast_market_data(symbol)
}

OrderBook {
  symbol: Symbol
  bids: SortedMap<Price, List<Order>>  // 降序
  asks: SortedMap<Price, List<Order>>  // 升序
  last_price: Price
  
  add_order(order_id, order):
    if order.side == BUY:
      bids[order.price].append(order)
    else:
      asks[order.price].append(order)
  
  match_limit_orders() -> List<Trade>:
    trades = []
    while bids.max_price() >= asks.min_price():
      bid = bids.max_price_order()
      ask = asks.min_price_order()
      
      quantity = min(bid.quantity, ask.quantity)
      base_price = ask.price  // taker价格
      
      // 计算Kyle Lambda市场冲击(在成交时)
      liquidity = self.total_depth()
      volatility = get_company(self.symbol).volatility
      kyle_lambda = calculate_kyle_lambda(liquidity, volatility)
      market_impact = kyle_lambda * (quantity / sqrt(liquidity))
      
      // 最终成交价 = 基础价格 + 市场冲击
      execution_price = base_price * (1 + market_impact)
      
      trades.append(Trade(bid, ask, execution_price, quantity))
      
      bid.quantity -= quantity
      ask.quantity -= quantity
      
      if bid.quantity == 0: bids.remove(bid)
      if ask.quantity == 0: asks.remove(ask)
    
    return trades
  
  calculate_order_imbalance() -> float:
    total_bid_volume = sum(bids.volumes())
    total_ask_volume = sum(asks.volumes())
    return (total_bid_volume - total_ask_volume) / (total_bid_volume + total_ask_volume)
  
  get_depth(side: OrderSide) -> int:
    if side == BUY:
      return sum(bids.volumes())
    else:
      return sum(asks.volumes())
}
```

### 价格更新算法

价格更新计算理论公允价格，与实际成交价分离。

```
update_price(symbol: Symbol, book: OrderBook):
  company = economy_engine.get_company(symbol)
  macro_state = macro_engine.get_state()
  
  // 计算各个因素
  order_imbalance = book.calculate_order_imbalance()
  liquidity = book.total_depth()
  sentiment = company.sentiment
  intrinsic_value = company.intrinsic_value
  current_fair_price = company.fair_price  // 理论价格
  mean_reversion = 0.001  // 回归系数
  macro_factor = macro_state.interest_rate * -0.0002
  noise = random_normal(0, 0.0001)
  
  // 价格变动公式(计算理论公允价格)
  price_change = (
    order_imbalance * calculate_liquidity_factor(liquidity) +
    sentiment * 0.0005 +
    (intrinsic_value - current_fair_price) * mean_reversion +
    macro_factor +
    noise
  )
  
  // 更新理论公允价格
  new_fair_price = current_fair_price * (1 + price_change)
  
  // 限制单次变动幅度
  max_change = 0.05  // 5%
  if abs(price_change) > max_change:
    new_fair_price = current_fair_price * (1 + sign(price_change) * max_change)
  
  company.fair_price = new_fair_price
  
  // 显示价格使用最后成交价
  if book.has_recent_trades():
    company.display_price = book.last_trade_price
  else:
    // 无成交时使用理论价格
    company.display_price = new_fair_price
  
  // 做市商和AI使用理论价格
  // K线使用成交价
  
  // 检查熔断(基于显示价格)
  daily_change = (company.display_price - company.opening_price) / company.opening_price
  if abs(daily_change) > 0.20:
    trigger_circuit_breaker(symbol)

calculate_kyle_lambda(liquidity: float, volatility: float) -> float:
  // Kyle Lambda: 衡量订单流对价格的影响
  // lambda = volatility / sqrt(liquidity)
  base_lambda = volatility / sqrt(liquidity)
  
  // 调整因子
  return base_lambda * 0.1  // 缩放到合理范围

calculate_liquidity_factor(liquidity: float) -> float:
  // 流动性越低，订单不平衡的影响越大
  if liquidity < 1000:
    return 0.01  // 低流动性，高影响
  elif liquidity < 10000:
    return 0.001
  else:
    return 0.0001  // 高流动性，低影响
```

### 经济引擎

经济引擎管理所有公司的经济状态和更新。

```
EconomyEngine {
  companies: Map<Symbol, Company>
  sectors: Map<SectorId, Sector>
  
  on_day_cycle():
    for company in companies:
      if company.status == BANKRUPT:
        continue
      
      update_intrinsic_value(company)
      publish_earnings(company)
      pay_dividends(company)
      
      // 检查财务健康
      company.check_financial_health()
      
      // 处理状态变化
      if company.status == DISTRESSED:
        broadcast_warning(company, "Company entering financial distress")
      elif company.status == DELISTING_WARNING:
        broadcast_warning(company, "Company may be delisted soon")
      elif company.status == BANKRUPT:
        handle_bankruptcy(company)
  
  handle_bankruptcy(company: Company):
    log_info(f"Company {company.symbol} is bankrupt")
    
    // 标记为退市
    company.delisting_date = current_date()
    
    // 股票价格归零
    company.display_price = 0
    company.fair_price = 0
    
    // 清空订单簿
    exchange_engine.clear_order_book(company.symbol)
    
    // 通知所有持有者
    for player in get_shareholders(company.symbol):
      player.positions[company.symbol] = 0  // 持仓归零
      notify_player(player.id, f"{company.symbol} has been delisted due to bankruptcy")
    
    // 广播事件
    event_engine.broadcast_event(BankruptcyEvent{
      symbol: company.symbol,
      reason: "negative equity for 30 consecutive days"
    })
    
    // 记录到事件日志
    event_log.append(CompanyBankruptEvent{company.symbol, timestamp: now()})
  
  on_week_cycle():
    for sector in sectors:
      update_sector_growth(sector)
  
  update_intrinsic_value(company: Company):
    macro_growth = macro_engine.get_growth_rate()
    interest_rate = macro_engine.get_interest_rate()
    
    // 确定性公式
    growth_contribution = company.growth_rate * macro_growth
    debt_cost = company.debt_ratio * interest_rate
    
    company.intrinsic_value += growth_contribution - debt_cost
    
    // 创新影响
    if company.innovation > 0.8:
      company.intrinsic_value *= 1.01
  
  publish_earnings(company: Company):
    // 基于增长率生成收入和利润
    company.revenue *= (1 + company.growth_rate)
    company.profit = company.revenue * (0.1 + random_uniform(0, 0.1))
    
    // 计算EPS
    eps = company.profit / company.shares_outstanding
    
    // 财报影响情绪
    expected_eps = company.expected_eps
    surprise = (eps - expected_eps) / expected_eps
    company.sentiment += surprise * 10
    company.sentiment = clamp(company.sentiment, -30, 30)
}

Company {
  symbol: Symbol
  name: String
  sector: SectorId
  
  // 经济属性(确定性)
  revenue: float
  profit: float
  growth_rate: float
  debt_ratio: float
  innovation: float
  intrinsic_value: float
  shares_outstanding: int
  cash: float
  debt: float
  
  // 市场属性(受AI影响)
  base_sentiment: float  // 基础情绪 [-30, 30]
  event_sentiment_modifier: float  // 事件修正
  volatility: float
  
  // 价格属性
  fair_price: float  // 理论公允价格(用于AI和做市商)
  display_price: float  // 显示价格(最后成交价，用于K线)
  opening_price: float
  expected_eps: float
  
  // 生存状态
  status: CompanyStatus  // HEALTHY, DISTRESSED, DELISTING_WARNING, BANKRUPT
  distressed_days: int  // 连续困境天数
  delisting_date: Optional<Date>
  
  get_effective_sentiment() -> float:
    return base_sentiment + event_sentiment_modifier
  
  calculate_equity() -> float:
    return cash - debt + intrinsic_value * shares_outstanding
  
  check_financial_health():
    equity = calculate_equity()
    
    if equity >= 0 and debt_ratio < 1.0:
      status = HEALTHY
      distressed_days = 0
    elif equity < 0 or debt_ratio >= 1.0:
      distressed_days += 1
      
      if distressed_days >= 30:  // 连续30天
        status = BANKRUPT
      elif distressed_days >= 15:  // 连续15天
        status = DELISTING_WARNING
      elif distressed_days >= 5:  // 连续5天
        status = DISTRESSED
}

Sector {
  id: SectorId
  name: String
  growth_rate: float
  companies: List<Symbol>
}
```

### 宏观引擎

宏观引擎维护全局经济状态并应用AI政策决策。

```
MacroEngine {
  interest_rate: float
  inflation_rate: float
  unemployment_rate: float
  gdp_growth: float
  liquidity: float
  
  economic_cycle: EconomicCycle  // boom, bubble, crash, recovery
  cycle_duration: int  // 当前周期持续时间
  
  on_macro_cycle():
    // 调用宏观AI
    central_bank_output = ai_orchestrator.call_central_bank_gpt()
    government_output = ai_orchestrator.call_government_gpt()
    
    apply_monetary_policy(central_bank_output)
    apply_fiscal_policy(government_output)
  
  on_month_cycle():
    evaluate_cycle_transition()
  
  apply_monetary_policy(policy: CentralBankOutput):
    // 验证范围
    rate_change = clamp(policy.interest_rate_change, -0.5, 0.5)
    interest_rate += rate_change
    interest_rate = max(0, interest_rate)
    
    liquidity += policy.liquidity_injection
  
  apply_fiscal_policy(policy: GovernmentOutput):
    // 税收影响公司利润
    for company in economy_engine.companies:
      company.profit *= (1 - policy.tax_change)
  
  evaluate_cycle_transition():
    cycle_duration += 1
    
    match economic_cycle:
      BOOM:
        if bubble_score > 70 and cycle_duration > 3:
          transition_to(BUBBLE)
      BUBBLE:
        if crash_probability > 0.7 or cycle_duration > 6:
          transition_to(CRASH)
      CRASH:
        if cycle_duration > 2:
          transition_to(RECOVERY)
      RECOVERY:
        if gdp_growth > 0.03 and cycle_duration > 4:
          transition_to(BOOM)
  
  transition_to(new_cycle: EconomicCycle):
    economic_cycle = new_cycle
    cycle_duration = 0
    
    // 应用周期效应
    match new_cycle:
      BOOM:
        gdp_growth = 0.04
        for company in economy_engine.companies:
          company.growth_rate *= 1.2
          company.volatility *= 0.8
      BUBBLE:
        for company in economy_engine.companies:
          company.sentiment += 10
      CRASH:
        for company in economy_engine.companies:
          company.current_price *= 0.7
          company.volatility *= 2.0
          company.sentiment -= 20
      RECOVERY:
        gdp_growth = 0.01
        for company in economy_engine.companies:
          company.growth_rate *= 1.1
}
```

### AI调度器

AI调度器是所有LLM调用的中心协调者，包含智能限流机制。

```
AIOrchestrator {
  llm_client: LLMClient
  memory_store: VectorDatabase
  rate_controller: AIRateController
  
  // AI代理实例
  central_bank_gpt: CentralBankAgent
  government_gpt: GovernmentAgent
  fund_gpts: List<FundAgent>
  news_gpt: NewsAgent
  social_gpt: SocialAgent
  analyst_gpt: AnalystAgent
  ceo_gpts: Map<Symbol, CEOAgent>
  
  call_fund_gpts_batch() -> List<FundOutput>:
    // 使用限流控制器决定哪些AI需要真正调用
    funds_to_call = rate_controller.select_funds_to_update(fund_gpts)
    
    // 批量调用选中的AI
    prompts = []
    for fund in funds_to_call:
      market_state = collect_market_state()
      memory = memory_store.retrieve(fund.id, market_state)
      prompt = build_fund_prompt(fund, market_state, memory)
      prompts.append((fund.id, prompt))
    
    // 并行调用
    responses = llm_client.complete_batch([p for _, p in prompts], max_batch=50)
    
    // 解析输出
    outputs = {}
    for i, (fund_id, _) in enumerate(prompts):
      output = parse_json(responses[i])
      validate_fund_output(output)
      
      // 风险过滤
      output.actions = risk_engine.check_ai_output_risk(fund_id, output.actions)
      
      outputs[fund_id] = output
    
    // 对未调用的AI，使用上次决策+噪声
    for fund in fund_gpts:
      if fund.id not in outputs:
        outputs[fund.id] = rate_controller.get_cached_decision(fund.id)
    
    return list(outputs.values())
  
  call_central_bank_gpt() -> CentralBankOutput:
    // 收集输入
    market_state = collect_market_state()
    macro_state = macro_engine.get_state()
    
    // 检索记忆(只检索重要记忆)
    memory = memory_store.retrieve_filtered("central_bank", market_state)
    
    // 构建prompt
    prompt = build_central_bank_prompt(market_state, macro_state, memory)
    
    // 调用LLM
    response = llm_client.complete(prompt)
    
    // 解析和验证
    output = parse_json(response)
    validate_central_bank_output(output)
    
    // 只存储重要决策
    if should_store_memory(output):
      memory_store.store("central_bank", {
        input: market_state,
        output: output,
        timestamp: now()
      })
    
    return output
  
  should_store_memory(output) -> bool:
    // 只存储重要决策
    if abs(output.interest_rate_change) > 0.1:
      return true  // 大幅利率变动
    if output.liquidity_injection > 1000000:
      return true  // 大规模流动性注入
    if output.policy_tone != "neutral":
      return true  // 非中性政策
    
    // 随机存储10%的普通决策
    return random() < 0.1

VectorDatabase {
  retrieve_filtered(agent_id: str, current_state: JSON, top_k: int = 5) -> List<Memory>:
    current_embedding = embed(current_state)
    
    // 检索相似记忆
    candidates = similarity_search(
      collection="ai_memories",
      query_vector=current_embedding,
      filter={"agent_id": agent_id},
      limit=top_k * 2  // 检索更多候选
    )
    
    // 应用记忆衰减
    current_time = now()
    scored_memories = []
    
    for memory in candidates:
      age_days = (current_time - memory.timestamp) / 86400
      decay_factor = exp(-age_days / 30)  // 30天半衰期
      
      score = memory.similarity_score * decay_factor
      scored_memories.append((score, memory))
    
    // 返回top_k个最高分记忆
    scored_memories.sort(reverse=True)
    return [m for _, m in scored_memories[:top_k]]
}
  
  validate_central_bank_output(output):
    assert -0.5 <= output.interest_rate_change <= 0.5
    assert output.liquidity_injection >= 0
    assert output.policy_tone in ["dovish", "neutral", "hawkish"]
  
  validate_fund_output(output):
    for action in output.actions:
      assert action.type in ["buy", "sell", "hold"]
      assert action.quantity > 0
      assert action.symbol in valid_symbols
}

AIRateController {
  last_call_time: Map<FundId, Timestamp>
  last_decision: Map<FundId, FundOutput>
  performance_tracker: Map<FundId, PerformanceMetrics>
  
  select_funds_to_update(funds: List<FundAgent]) -> List<FundAgent>:
    selected = []
    
    for fund in funds:
      // 计算优先级分数
      priority = calculate_priority(fund)
      
      // 高优先级的一定调用
      if priority > 0.8:
        selected.append(fund)
      // 中等优先级的概率调用
      elif priority > 0.5 and random() < 0.5:
        selected.append(fund)
      // 低优先级的小概率调用
      elif random() < 0.1:
        selected.append(fund)
    
    // 确保至少调用10%的AI
    min_calls = max(len(funds) * 0.1, 5)
    if len(selected) < min_calls:
      remaining = [f for f in funds if f not in selected]
      selected.extend(random_sample(remaining, min_calls - len(selected)))
    
    return selected
  
  calculate_priority(fund: FundAgent) -> float:
    metrics = performance_tracker.get(fund.id)
    
    priority = 0.0
    
    // 1. 持仓变化大 -> 高优先级
    position_change = metrics.recent_position_change
    priority += min(position_change / 0.5, 0.3)
    
    // 2. 最近亏损 -> 高优先级(需要调整策略)
    if metrics.recent_returns < -0.05:
      priority += 0.3
    
    // 3. 高风险持仓 -> 高优先级
    if metrics.portfolio_risk > 0.7:
      priority += 0.2
    
    // 4. 长时间未更新 -> 提高优先级
    time_since_last_call = now() - last_call_time.get(fund.id, 0)
    if time_since_last_call > 60:  // 超过1分钟
      priority += 0.2
    
    return min(priority, 1.0)
  
  get_cached_decision(fund_id: FundId) -> FundOutput:
    // 获取上次决策
    last_output = last_decision.get(fund_id)
    
    // 添加随机噪声
    noisy_output = add_noise_to_decision(last_output)
    
    return noisy_output
  
  add_noise_to_decision(output: FundOutput) -> FundOutput:
    // 对数量添加±10%的随机噪声
    noisy_actions = []
    for action in output.actions:
      noisy_quantity = action.quantity * (1 + random_uniform(-0.1, 0.1))
      noisy_actions.append(FundAction{
        type: action.type,
        symbol: action.symbol,
        quantity: int(noisy_quantity),
        urgency: action.urgency
      })
    
    return FundOutput{actions: noisy_actions, reasoning: output.reasoning}
}
```

### AI Prompt结构

所有AI的prompt遵循统一结构：

```
build_central_bank_prompt(market_state, macro_state, memory) -> str:
  return f"""
You are the central bank of a simulated economy. Your goal is to maintain price stability and economic growth.

## Current Market State
- Average stock price change: {market_state.avg_price_change}%
- Market volatility: {market_state.volatility}
- Trading volume: {market_state.volume}

## Macroeconomic Indicators
- Interest rate: {macro_state.interest_rate}%
- Inflation: {macro_state.inflation_rate}%
- Unemployment: {macro_state.unemployment_rate}%
- GDP growth: {macro_state.gdp_growth}%

## Recent Memory
{format_memory(memory)}

## Your Decision
Provide your monetary policy decision in JSON format:
{{
  "interest_rate_change": <float between -0.5 and 0.5>,
  "liquidity_injection": <float >= 0>,
  "policy_tone": <"dovish" | "neutral" | "hawkish">,
  "risk_warning": <string>,
  "reasoning": <string>
}}
"""
```

### 事件引擎

事件引擎生成和应用市场事件，使用modifier模式避免永久污染。

```
EventEngine {
  active_events: List<Event>
  event_history: List<Event>
  
  on_macro_cycle():
    // 从AI生成事件
    news = ai_orchestrator.call_news_gpt()
    apply_news_event(news)
    
    social = ai_orchestrator.call_social_gpt()
    apply_social_event(social)
    
    // 随机黑天鹅事件
    if random() < 0.001:  // 0.1%概率
      generate_black_swan()
    
    // 更新事件持续时间
    update_active_events()
  
  apply_news_event(news: NewsOutput):
    event = Event {
      type: "news",
      headline: news.headline,
      sector: news.sector,
      sentiment_modifier: news.sentiment,
      volatility_modifier: news.volatility_impact,
      duration: 60,  // 持续60秒
      remaining_duration: 60
    }
    
    active_events.append(event)
    
    // 影响相关公司(使用modifier)
    for company in economy_engine.get_sector_companies(news.sector):
      company.event_sentiment_modifier += news.sentiment * news.credibility
      company.volatility += news.volatility_impact
  
  generate_black_swan():
    event_types = [
      "pandemic", "war", "financial_crisis", 
      "tech_breakthrough", "natural_disaster"
    ]
    event_type = random_choice(event_types)
    
    event = Event {
      type: "black_swan",
      subtype: event_type,
      global_sentiment_modifier: -20,
      global_volatility_modifier: 0.05,
      duration: 300,
      remaining_duration: 300
    }
    
    active_events.append(event)
    
    // 全局影响(使用modifier)
    for company in economy_engine.companies:
      company.event_sentiment_modifier += event.global_sentiment_modifier
      company.volatility += event.global_volatility_modifier
  
  update_active_events():
    // 减少事件持续时间
    for event in active_events:
      event.remaining_duration -= 1
    
    // 移除过期事件并恢复modifier
    expired_events = [e for e in active_events if e.remaining_duration <= 0]
    
    for event in expired_events:
      remove_event_effects(event)
      active_events.remove(event)
      event_history.append(event)
  
  remove_event_effects(event: Event):
    // 事件结束时移除modifier
    if event.type == "news":
      for company in economy_engine.get_sector_companies(event.sector):
        company.event_sentiment_modifier -= event.sentiment_modifier
        company.volatility -= event.volatility_modifier
    
    elif event.type == "black_swan":
      for company in economy_engine.companies:
        company.event_sentiment_modifier -= event.global_sentiment_modifier
        company.volatility -= event.global_volatility_modifier
}
```

### 玩家系统

玩家可以通过多种方式与系统交互。

```
PlayerManager {
  players: Map<PlayerId, Player>
  
  create_player_fund(player_id: PlayerId, strategy: FundStrategy):
    fund = FundAgent {
      id: generate_fund_id(),
      owner: player_id,
      capital: player.cash,
      strategy_type: strategy.type,
      risk_tolerance: strategy.risk_tolerance,
      custom_instructions: strategy.instructions
    }
    
    ai_orchestrator.register_fund(fund)
    player.managed_fund = fund.id
  
  publish_player_research(player_id: PlayerId, research: ResearchReport):
    // 玩家研究进入新闻AI的上下文
    ai_orchestrator.add_news_context({
      source: "player_research",
      author: player_id,
      content: research.content,
      credibility: player.reputation_score
    })
  
  post_social_message(player_id: PlayerId, message: str):
    // 玩家发言影响社交情绪
    ai_orchestrator.add_social_context({
      source: "player",
      author: player_id,
      message: message,
      influence: player.follower_count
    })
  
  update_player_reputation(player_id: PlayerId):
    player = players[player_id]
    
    // 基于历史表现计算信誉
    returns = calculate_returns(player)
    consistency = calculate_consistency(player)
    
    player.reputation_score = 0.7 * returns + 0.3 * consistency
    
    // AI会参考玩家信誉
    if player.reputation_score > 0.8:
      // 其他AI可能跟随这个玩家
      pass
}

Player {
  id: PlayerId
  username: String
  
  // 资产
  cash: float
  positions: Map<Symbol, Position>
  
  // 社交
  reputation_score: float
  follower_count: int
  
  // 玩家创建的实体
  managed_fund: Optional<FundId>
  owned_companies: List<Symbol>
  
  calculate_portfolio_value() -> float:
    total = cash
    for symbol, position in positions:
      price = exchange_engine.get_price(symbol)
      total += position.quantity * price
    return total
}

Position {
  symbol: Symbol
  quantity: int
  avg_cost: float
  
  unrealized_pnl(current_price: float) -> float:
    return (current_price - avg_cost) * quantity
}
```

## 数据模型

### 订单模型

```
Order {
  id: OrderId
  player_id: PlayerId
  symbol: Symbol
  side: OrderSide  // BUY, SELL
  type: OrderType  // MARKET, LIMIT, STOP_LOSS, TAKE_PROFIT
  quantity: int
  price: Optional<float>  // 限价单需要
  stop_price: Optional<float>  // 止损/止盈需要
  status: OrderStatus  // PENDING, FILLED, CANCELLED
  timestamp: Timestamp
}

Trade {
  id: TradeId
  symbol: Symbol
  buyer_order_id: OrderId
  seller_order_id: OrderId
  price: float
  quantity: int
  timestamp: Timestamp
  buyer_is_maker: bool
}
```

### AI输出模型

```
CentralBankOutput {
  interest_rate_change: float  // [-0.5, 0.5]
  liquidity_injection: float  // >= 0
  policy_tone: str  // "dovish", "neutral", "hawkish"
  risk_warning: str
  reasoning: str
}

GovernmentOutput {
  tax_change: float  // [-0.1, 0.1]
  regulation_level: float  // [0, 1]
  trade_tensions: float  // [0, 1]
  sanction_target: Optional<Symbol>
}

FundOutput {
  actions: List<FundAction>
  reasoning: str
}

FundAction {
  type: str  // "buy", "sell", "hold"
  symbol: Symbol
  quantity: int
  urgency: float  // [0, 1]
}

NewsOutput {
  headline: str
  sector: SectorId
  sentiment: float  // [-30, 30]
  volatility_impact: float  // [0, 0.05]
  credibility: float  // [0, 1]
}

SocialOutput {
  hype_level: float  // [0, 100]
  fear_level: float  // [0, 100]
  sentiment_shift: float  // [-10, 10]
  rumor_probability: float  // [0, 1]
  trending_symbols: List<Symbol>
}

AnalystOutput {
  market_phase: str  // "bull", "bear", "sideways"
  crash_probability: float  // [0, 1]
  bubble_score: float  // [0, 100]
  sector_rotation: Map<SectorId, float>  // 推荐权重
}

CEOOutput {
  buyback: int  // 回购股数
  issue_shares: int  // 增发股数
  product_announce: Optional<str>
  dividend_change: float
}
```

### 数据库模式

#### Redis (内存缓存)

```
// 当前价格
price:{symbol}:fair -> float
price:{symbol}:display -> float

// 订单簿(支持价格-时间优先)
// 使用组合score: price * 1e12 - timestamp
// 买单: score = price * 1e12 - timestamp (价格高的先，时间早的先)
// 卖单: score = -price * 1e12 - timestamp (价格低的先，时间早的先)
orderbook:{symbol}:bids -> SortedSet<order_id, score>
orderbook:{symbol}:asks -> SortedSet<order_id, score>
order:{order_id} -> Order (JSON)

// 玩家状态
player:{player_id}:cash -> float
player:{player_id}:positions -> Hash<symbol, quantity>

// 市场数据
market:volume:{symbol} -> int
market:last_trade:{symbol} -> Trade (JSON)

// 行情延迟(每个玩家看到的价格有延迟)
player:{player_id}:market_data:{symbol} -> {price, timestamp}
```

#### ClickHouse (历史数据)

```sql
CREATE TABLE price_history (
  symbol String,
  timestamp DateTime,
  open Float64,
  high Float64,
  low Float64,
  close Float64,
  volume UInt64
) ENGINE = MergeTree()
ORDER BY (symbol, timestamp);

CREATE TABLE trades (
  trade_id String,
  symbol String,
  timestamp DateTime,
  price Float64,
  quantity UInt64,
  buyer_id String,
  seller_id String,
  buyer_is_maker Bool
) ENGINE = MergeTree()
ORDER BY (symbol, timestamp);

CREATE TABLE company_financials (
  symbol String,
  date Date,
  revenue Float64,
  profit Float64,
  eps Float64,
  growth_rate Float64,
  debt_ratio Float64
) ENGINE = MergeTree()
ORDER BY (symbol, date);

CREATE TABLE ai_decisions (
  agent_type String,
  agent_id String,
  timestamp DateTime,
  input_state String,  -- JSON
  output_decision String,  -- JSON
  reasoning String
) ENGINE = MergeTree()
ORDER BY (agent_type, timestamp);
```

#### 向量数据库 (AI记忆)

```
Collection: ai_memories

Document {
  agent_id: String
  agent_type: String
  timestamp: Timestamp
  
  // 嵌入向量
  state_embedding: Vector<float>[512]
  
  // 原始数据
  market_state: JSON
  decision: JSON
  outcome: {
    returns: float
    success: bool
  }
  
  // 元数据
  economic_cycle: String
  market_phase: String
}

// 查询示例
retrieve_similar_memories(agent_id, current_state, top_k=5):
  current_embedding = embed(current_state)
  return vector_db.similarity_search(
    collection="ai_memories",
    query_vector=current_embedding,
    filter={"agent_id": agent_id},
    limit=top_k
  )
```

## 正确性属性

属性是关于系统行为的特征，应该在所有有效执行中保持为真。属性是人类可读规范和机器可验证正确性保证之间的桥梁。

### 属性 1: 时间压缩比率一致性

*对于任意*时间段，游戏时间的流逝应该是真实时间流逝的360倍(10秒真实时间 = 1小时游戏时间)

**验证: 需求 1.1**

### 属性 2: 时间刻度执行频率

*对于任意*时间刻度类型(MicroTick/TradeCycle/MacroCycle/DayCycle/WeekCycle/MonthCycle)，其触发间隔应该与规定的周期一致(误差在±50ms内)

**验证: 需求 1.2, 1.4, 17.1, 17.2, 17.3, 17.4, 17.5, 17.6, 17.7**

### 属性 3: 时间刻度同步性

*对于任意*两个时间刻度，较长周期的触发时刻应该对齐到较短周期的边界(例如DayCycle应该在MicroTick边界触发)

**验证: 需求 1.3**

### 属性 4: 订单提交后可检索

*对于任意*有效订单，提交到交易所后应该能在对应股票的订单簿中找到(除非已成交或取消)

**验证: 需求 2.1**

### 属性 5: 订单撮合价格-时间优先

*对于任意*订单簿状态，撮合结果应该遵循价格优先原则(最高买价匹配最低卖价)，相同价格遵循时间优先原则(先到先得)

**验证: 需求 2.3**

### 属性 6: 订单成交账户更新

*对于任意*成交的订单，买方的现金应该减少(价格×数量)且持仓增加，卖方的现金应该增加且持仓减少

**验证: 需求 20.2**

### 属性 7: 投资组合价值计算

*对于任意*玩家，其投资组合总价值应该等于现金余额加上所有持仓的市值(数量×当前价格)

**验证: 需求 20.3**

### 属性 8: 价格更新公式一致性

*对于任意*股票，每个MicroTick的价格变动应该符合指定公式: price_change = order_imbalance * liquidity_factor + sentiment * 0.0005 + (intrinsic_value - price) * mean_reversion + macro_factor + noise

**验证: 需求 4.1, 4.2**

### 属性 9: 均值回归效应

*对于任意*股票，如果当前价格低于内在价值，价格变动应该有正的均值回归分量；如果高于内在价值，应该有负的均值回归分量

**验证: 需求 4.4**

### 属性 10: 内在价值更新公式

*对于任意*公司，每个DayCycle的内在价值更新应该符合公式: intrinsic_value += growth_rate * macro_growth - debt_ratio * interest_rate

**验证: 需求 3.2**

### 属性 11: AI输出范围限制

*对于任意*AI代理的输出，所有数值字段应该在规定范围内: sentiment ∈ [-30, 30], volatility ≤ 0.05, interest_rate_change ∈ [-0.5, 0.5]

**验证: 需求 10.5, 5.3, 7.2**

### 属性 12: AI无法直接修改核心经济属性

*对于任意*AI代理的输出，不应该包含对公司核心经济属性(revenue, profit, growth_rate, debt_ratio, intrinsic_value)的直接修改指令

**验证: 需求 3.3**

### 属性 13: 熔断机制触发

*对于任意*股票，如果单日价格变动超过20%(相对开盘价)，应该触发熔断机制暂停交易5分钟游戏时间

**验证: 需求 14.1**

### 属性 14: 订单速率限制

*对于任意*玩家或AI代理，在任意1秒窗口内提交的订单数量不应该超过10笔

**验证: 需求 14.3**

### 属性 15: 经济周期状态效应

*对于任意*经济周期状态，系统应该应用相应的效应: boom状态提高growth_rate降低volatility，bubble状态提高sentiment，crash状态降低价格提高volatility，recovery状态恢复growth_rate

**验证: 需求 18.3, 18.4, 18.5, 18.6**

### 属性 16: 市价单立即成交

*对于任意*市价单，如果订单簿有对手方流动性，应该立即成交(在同一个MicroTick内)

**验证: 需求 19.2**

### 属性 17: 限价单价格保护

*对于任意*限价买单，成交价格不应该高于限价；对于任意限价卖单，成交价格不应该低于限价

**验证: 需求 19.3**

### 属性 18: 止损单触发条件

*对于任意*止损单，只有当价格达到或穿过止损价格时才应该被触发执行

**验证: 需求 19.4**

### 属性 19: 止盈单触发条件

*对于任意*止盈单，只有当价格达到或穿过止盈价格时才应该被触发执行

**验证: 需求 19.5**

### 属性 20: 订单ID唯一性

*对于任意*两个订单，它们的订单ID应该是唯一的(不重复)

**验证: 需求 19.6**

### 属性 21: 股息发放

*对于任意*持有股票的玩家，每个DayCycle应该收到股息(如果公司发放股息)，股息金额应该等于每股股息乘以持仓数量

**验证: 需求 20.5**

### 属性 22: 回购减少流通股

*对于任意*公司，当执行股票回购时，流通股数量应该减少回购数量

**验证: 需求 9.4**

### 属性 23: 增发增加流通股

*对于任意*公司，当执行股票增发时，流通股数量应该增加增发数量

**验证: 需求 9.5**

### 属性 24: 房间状态隔离

*对于任意*两个不同的房间，一个房间的市场状态变化(价格、订单、玩家)不应该影响另一个房间

**验证: 需求 15.3**

### 属性 25: 广播消息到达性

*对于任意*房间内的重要事件(价格变动、成交、事件触发)，所有连接到该房间的玩家客户端应该收到广播消息

**验证: 需求 2.6, 8.3, 11.4, 15.5, 18.7**

### 属性 26: 配置参数验证

*对于任意*配置文件，系统启动时应该验证所有必需参数存在且在有效范围内，如果无效则使用默认值

**验证: 需求 21.2, 21.3, 21.4**

### 属性 27: AI记忆存储和检索

*对于任意*AI代理，其决策和结果应该被存储为记忆，后续构建prompt时应该能检索到相关的历史记忆

**验证: 需求 13.2, 13.3**

### 属性 28: 事件影响范围限制

*对于任意*事件，其影响应该仅限于sentiment、volatility、intrinsic_value、policy这些参数，不应该直接修改其他系统状态

**验证: 需求 11.2**

### 属性 29: 玩家基金创建

*对于任意*玩家，当创建基金时，应该分配一个新的FundGPT实例，该实例使用玩家定义的策略参数

**验证: 需求 12.1**

### 属性 30: 日志记录完整性

*对于任意*重要操作(AI调用、订单提交、价格变动、事件触发)，应该有相应的日志记录

**验证: 需求 22.1, 22.2, 22.3, 22.4**

### 属性 31: 资金预留正确性

*对于任意*买单，提交前应该预留足够的现金；对于任意卖单，应该预留足够的持仓；预留的资金/持仓不应该被其他订单使用

**验证: 新增需求 - 清算引擎**

### 属性 32: 交易结算原子性

*对于任意*成交的交易，买方现金减少和持仓增加、卖方现金增加和持仓减少应该原子性完成，不存在中间状态

**验证: 新增需求 - 清算引擎**

### 属性 33: 风险限制有效性

*对于任意*订单，如果违反风险限制(单笔订单过大、仓位过度集中、行业暴露过高、杠杆过高)，应该被拒绝

**验证: 新增需求 - 风险引擎**

### 属性 34: 做市商流动性提供

*对于任意*流动性不足的股票(订单簿深度低于阈值)，做市商应该提供买卖报价

**验证: 新增需求 - 做市商引擎**

### 属性 35: 做市商库存管理

*对于任意*做市商持仓，当库存偏离目标时，做市商的报价应该倾斜以减少库存(库存过多时降低卖价提高买价)

**验证: 新增需求 - 做市商引擎**

### 属性 36: 订单延迟模拟

*对于任意*订单，从提交到实际进入订单簿的时间应该符合该参与者的延迟配置(均值和标准差)

**验证: 新增需求 - 延迟引擎**

### 属性 37: Kyle Lambda市场冲击

*对于任意*大额订单流，价格变动应该包含市场冲击分量，冲击大小与订单规模成正比，与流动性平方根成反比

**验证: 新增需求 - 价格更新算法**

### 属性 38: 防wash trading

*对于任意*两个订单，如果买方和卖方是同一参与者或同一所有者控制的不同实体，撮合应该被阻止

**验证: 新增需求 - 交易所引擎**

### 属性 39: 公司破产处理

*对于任意*公司，如果权益为负或负债率超过1.5，应该被标记为破产，股票退市，持仓归零

**验证: 新增需求 - 经济引擎**

### 属性 40: 股票回购效果

*对于任意*公司回购操作，流通股数量应该减少，每股价值应该相应增加

**验证: 需求 9.4**

### 属性 41: 股票增发效果

*对于任意*公司增发操作，流通股数量应该增加，现有股东持股比例应该被稀释

**验证: 需求 9.5**

### 属性 42: AI限流有效性

*对于任意*TradeCycle，实际调用LLM的AI数量应该少于总AI数量，优先调用高优先级AI(持仓变化大、最近亏损、高风险、长时间未更新)

**验证: 新增需求 - AI限流控制器**

### 属性 43: 缓存决策噪声

*对于任意*未被调用的AI，其使用的缓存决策应该包含随机噪声(数量±10%)，避免完全重复

**验证: 新增需求 - AI限流控制器**

### 属性 44: 事件日志可重放

*对于任意*事件日志，重放所有事件应该能够恢复到崩溃前的系统状态

**验证: 新增需求 - 事件日志**

### 属性 45: 时间倍率分离

*对于任意*时间段，交易时间、宏观时间、经济周期时间应该使用不同的压缩倍率(360x, 30x, 10x)

**验证: 新增需求 - 时间调度器**


## 错误处理

### 订单执行时间线(毫秒级)

完整的订单从提交到成交的执行流程：

```
时间轴 | 组件 | 操作
-------|------|------
0ms    | Gateway | 接收订单请求
1ms    | RateLimiter | 检查速率限制
2ms    | RiskEngine | 风险检查(仓位/杠杆/集中度)
5ms    | ClearingEngine | 估算成交价，预留资金/持仓
7ms    | LatencyEngine | 加入延迟队列
...    | (等待延迟) | 根据玩家类型延迟(1-120ms)
120ms  | LatencyEngine | 延迟到期，触发实际提交
121ms  | ExchangeEngine | 订单进入订单簿
122ms  | OrderBook | 撮合匹配
125ms  | OrderBook | 计算Kyle Lambda市场冲击
127ms  | ClearingEngine | 结算交易，更新账户
130ms  | EventLog | 写入事件日志
132ms  | ExchangeEngine | 广播成交信息
135ms  | Gateway | 发送确认给玩家(+玩家延迟)
```

关键时间点：
- 风控+清算: 5ms (必须快速)
- 撮合+冲击计算: 5ms
- 总延迟: 1-120ms (取决于玩家类型)
- 端到端: 135ms + 玩家延迟

### AI调用失败处理

当LLM调用失败或返回无效输出时：

1. **JSON解析失败**: 记录错误，重试最多3次，如果仍失败则使用默认保守策略
2. **输出范围验证失败**: 将超出范围的值截断到有效范围，记录警告
3. **必需字段缺失**: 使用该字段的默认值，记录警告
4. **LLM服务不可用**: 使用上一次成功的输出或预定义的默认策略，触发告警

```
handle_ai_failure(agent_type, error):
  log_error(agent_type, error)
  
  if retry_count < 3:
    retry_count += 1
    return retry_ai_call()
  
  // 使用默认策略
  match agent_type:
    "central_bank":
      return CentralBankOutput {
        interest_rate_change: 0,
        liquidity_injection: 0,
        policy_tone: "neutral",
        risk_warning: "AI unavailable, maintaining status quo"
      }
    "fund":
      return FundOutput {
        actions: [FundAction{type: "hold", symbol: "*", quantity: 0}]
      }
    // 其他代理类似
```

### 订单处理错误

1. **余额不足**: 拒绝订单，返回错误码INSUFFICIENT_FUNDS
2. **无效股票代码**: 拒绝订单，返回错误码INVALID_SYMBOL
3. **订单数量为0或负数**: 拒绝订单，返回错误码INVALID_QUANTITY
4. **限价单价格无效**: 拒绝订单，返回错误码INVALID_PRICE
5. **订单簿已满**: 拒绝订单，返回错误码ORDER_BOOK_FULL

```
validate_order(order: Order) -> Result<(), OrderError>:
  if order.quantity <= 0:
    return Err(INVALID_QUANTITY)
  
  if order.symbol not in valid_symbols:
    return Err(INVALID_SYMBOL)
  
  player = get_player(order.player_id)
  
  if order.side == BUY:
    required_cash = order.quantity * order.price
    if player.cash < required_cash:
      return Err(INSUFFICIENT_FUNDS)
  else:  // SELL
    position = player.positions.get(order.symbol, 0)
    if position < order.quantity:
      return Err(INSUFFICIENT_POSITION)
  
  return Ok(())
```

### 数据库错误

1. **Redis连接失败**: 尝试重连，如果失败则降级到内存模式，触发告警
2. **ClickHouse写入失败**: 缓存数据到本地队列，稍后重试
3. **向量数据库不可用**: AI记忆功能降级，使用最近的内存缓存

### 网络错误

1. **客户端断开连接**: 清理玩家会话，保存状态到数据库
2. **消息发送失败**: 重试3次，如果失败则记录并继续
3. **房间服务器崩溃**: Gateway自动将玩家重新路由到备用房间服务器

### 系统过载保护

1. **CPU使用率>90%**: 降低AI调用频率，跳过非关键的分析AI
2. **内存使用率>85%**: 清理旧的订单历史和事件记录
3. **订单队列积压**: 临时提高订单处理优先级，延迟非关键任务

## 测试策略

### 双重测试方法

系统采用单元测试和基于属性的测试(PBT)相结合的方法：

- **单元测试**: 验证特定示例、边界情况和错误条件
- **属性测试**: 验证通用属性在所有输入下都成立

两种测试方法是互补的，共同提供全面的覆盖。

### 属性测试配置

使用Hypothesis(Python)或fast-check(TypeScript)作为属性测试框架。

每个属性测试配置：
- 最少100次迭代(由于随机化)
- 每个测试必须引用设计文档中的属性
- 标签格式: `Feature: amstock-game, Property {number}: {property_text}`

示例(Python + Hypothesis):

```python
from hypothesis import given, strategies as st
import pytest

@given(
    real_time=st.floats(min_value=0, max_value=1000),
    game_time=st.floats(min_value=0, max_value=360000)
)
@pytest.mark.property_test
@pytest.mark.tag("Feature: amstock-game, Property 1: 时间压缩比率一致性")
def test_time_compression_ratio(real_time, game_time):
    """
    属性 1: 对于任意时间段，游戏时间的流逝应该是真实时间流逝的360倍
    """
    scheduler = TimeScheduler(compression_ratio=360)
    scheduler.advance(real_time)
    
    expected_game_time = real_time * 360
    actual_game_time = scheduler.get_game_time()
    
    assert abs(actual_game_time - expected_game_time) < 0.01

@given(
    order=st.builds(Order, 
        quantity=st.integers(min_value=1, max_value=1000),
        price=st.floats(min_value=0.01, max_value=1000),
        side=st.sampled_from([OrderSide.BUY, OrderSide.SELL])
    )
)
@pytest.mark.property_test
@pytest.mark.tag("Feature: amstock-game, Property 4: 订单提交后可检索")
def test_order_submission_retrievable(order):
    """
    属性 4: 对于任意有效订单，提交后应该能在订单簿中找到
    """
    exchange = ExchangeEngine()
    order_id = exchange.submit_order(order)
    
    order_book = exchange.get_order_book(order.symbol)
    assert order_book.contains(order_id)
```

### 单元测试重点

单元测试应该关注：

1. **具体示例**: 演示正确行为的典型案例
2. **边界情况**: 
   - 空订单簿
   - 单个订单
   - 价格为0或极大值
   - 时间刻度边界对齐
3. **错误条件**:
   - 余额不足
   - 无效输入
   - AI输出超出范围
4. **集成点**:
   - 引擎之间的交互
   - 数据库读写
   - 网络消息传递

示例单元测试:

```python
def test_market_order_immediate_execution():
    """测试市价单立即成交"""
    exchange = ExchangeEngine()
    
    # 设置订单簿
    exchange.submit_order(Order(
        side=OrderSide.SELL,
        type=OrderType.LIMIT,
        symbol="AAPL",
        quantity=100,
        price=150.0
    ))
    
    # 提交市价买单
    market_order = Order(
        side=OrderSide.BUY,
        type=OrderType.MARKET,
        symbol="AAPL",
        quantity=50
    )
    
    order_id = exchange.submit_order(market_order)
    
    # 验证立即成交
    order_status = exchange.get_order_status(order_id)
    assert order_status == OrderStatus.FILLED

def test_insufficient_funds_rejection():
    """测试余额不足时拒绝订单"""
    player = Player(cash=100.0)
    exchange = ExchangeEngine()
    
    order = Order(
        player_id=player.id,
        side=OrderSide.BUY,
        symbol="AAPL",
        quantity=10,
        price=150.0  # 需要1500，但只有100
    )
    
    with pytest.raises(OrderError) as exc:
        exchange.submit_order(order)
    
    assert exc.value.code == ErrorCode.INSUFFICIENT_FUNDS
```

### 测试数据生成策略

为属性测试编写智能生成器：

```python
# 生成有效的订单簿状态
@st.composite
def order_book_strategy(draw):
    symbol = draw(st.sampled_from(["AAPL", "GOOGL", "MSFT"]))
    
    # 生成买单(价格递减)
    num_bids = draw(st.integers(min_value=0, max_value=10))
    bids = []
    base_price = draw(st.floats(min_value=100, max_value=200))
    for i in range(num_bids):
        price = base_price - i * 0.5
        quantity = draw(st.integers(min_value=1, max_value=100))
        bids.append((price, quantity))
    
    # 生成卖单(价格递增)
    num_asks = draw(st.integers(min_value=0, max_value=10))
    asks = []
    ask_base = base_price + 1.0  # 确保有价差
    for i in range(num_asks):
        price = ask_base + i * 0.5
        quantity = draw(st.integers(min_value=1, max_value=100))
        asks.append((price, quantity))
    
    return OrderBook(symbol=symbol, bids=bids, asks=asks)

# 生成有效的公司状态
@st.composite
def company_strategy(draw):
    return Company(
        symbol=draw(st.text(min_size=3, max_size=5, alphabet=st.characters(whitelist_categories=('Lu',)))),
        revenue=draw(st.floats(min_value=1e6, max_value=1e12)),
        profit=draw(st.floats(min_value=0, max_value=1e11)),
        growth_rate=draw(st.floats(min_value=-0.5, max_value=0.5)),
        debt_ratio=draw(st.floats(min_value=0, max_value=1)),
        innovation=draw(st.floats(min_value=0, max_value=1)),
        intrinsic_value=draw(st.floats(min_value=1, max_value=1000)),
        sentiment=draw(st.floats(min_value=-30, max_value=30))
    )
```

### 模拟AI输出

在测试中，使用模拟的AI输出而不是真实的LLM调用：

```python
class MockAIOrchestrator:
    def call_central_bank_gpt(self):
        return CentralBankOutput(
            interest_rate_change=0.1,
            liquidity_injection=1000000,
            policy_tone="dovish",
            risk_warning="Test warning"
        )
    
    def call_fund_gpts_batch(self):
        return [
            FundOutput(actions=[
                FundAction(type="buy", symbol="AAPL", quantity=10)
            ])
        ]
```

### 集成测试

测试完整的执行循环：

```python
def test_full_micro_tick_cycle():
    """测试完整的MicroTick执行周期"""
    room = RoomServer()
    room.initialize()
    
    # 提交一些订单
    room.exchange_engine.submit_order(...)
    
    # 执行一个MicroTick
    room.time_scheduler.trigger_micro_tick()
    
    # 验证：
    # 1. 订单被撮合
    # 2. 价格被更新
    # 3. 玩家账户被更新
    # 4. 市场数据被广播
    assert room.exchange_engine.get_price("AAPL") != initial_price
    assert player.cash != initial_cash
```

### 性能测试

验证系统在负载下的表现：

```python
def test_order_throughput():
    """测试订单吞吐量"""
    exchange = ExchangeEngine()
    
    start_time = time.time()
    
    # 提交10000个订单
    for i in range(10000):
        exchange.submit_order(generate_random_order())
    
    elapsed = time.time() - start_time
    throughput = 10000 / elapsed
    
    # 应该能处理至少1000订单/秒
    assert throughput >= 1000

def test_ai_batch_call_latency():
    """测试AI批量调用延迟"""
    orchestrator = AIOrchestrator()
    
    start_time = time.time()
    
    # 批量调用50个FundGPT
    outputs = orchestrator.call_fund_gpts_batch()
    
    elapsed = time.time() - start_time
    
    # 批量调用应该在5秒内完成
    assert elapsed < 5.0
    assert len(outputs) == 50
```

### 测试覆盖率目标

- 核心引擎代码: >90%
- AI调度器: >85%
- 数据模型: >95%
- 错误处理路径: >80%

### 持续集成

所有测试应该在CI/CD管道中自动运行：

1. 每次提交运行单元测试和快速属性测试(10次迭代)
2. 每日运行完整属性测试(100次迭代)
3. 每周运行性能测试和压力测试
4. 测试失败阻止合并到主分支

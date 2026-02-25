# 设计修正补充文档

本文档记录对主设计文档的关键修正，以达到生产级交易所标准。

## 修正 1: 清算流程防穿仓

### 问题
撮合后Kyle impact改变成交价，但资金预留按旧价格，可能导致负余额。

### 解决方案

```
execute_trades(trades: List<Trade>):
  for trade in trades:
    // 1. 计算最终成交价(包含impact)
    final_price = trade.base_price + trade.market_impact
    
    // 2. 清算前检查(使用最终价格)
    buyer_required = final_price * trade.quantity * (1 + fee_rate)
    buyer_available = get_player(trade.buyer_id).cash - reserved_cash[trade.buyer_id]
    
    if buyer_available < buyer_required:
      log_error("Insufficient funds after impact calculation")
      cancel_trade(trade)
      continue
    
    // 3. 防wash trading
    if trade.buyer_id == trade.seller_id or same_owner(trade.buyer_id, trade.seller_id):
      log_warning(f"Blocked wash trade: {trade}")
      continue
    
    // 4. 结算交易
    clearing_engine.settle_trade(trade, final_price)
    
    // 5. 记录交易
    trade_history.append(trade)
    
    // 6. 广播成交信息
    broadcast_trade(trade)
```

### 资金预留改进

```
reserve_for_order(order: Order):
  if order.side == BUY:
    // 使用最坏情况估算
    worst_case_price = estimate_fill_price * 1.05  // 额外5%缓冲
    required_cash = worst_case_price * order.quantity * (1 + fee_rate)
```

## 修正 2: 价格模型完全分离

### 问题
MicroTick更新"市场价格"导致无成交也涨跌，K线与成交不一致。

### 解决方案

```
Company {
  // 理论价格(AI和做市商使用)
  fair_price: float
  
  // 显示价格(K线和UI使用)
  last_trade_price: float
  last_trade_time: Timestamp
  
  // 开盘价(用于熔断计算)
  opening_price: float
}

update_price(symbol: Symbol, book: OrderBook):
  company = economy_engine.get_company(symbol)
  
  // 只更新理论价格
  company.fair_price = calculate_fair_price(company, book, macro_state)
  
  // 显示价格只在成交时更新
  // (不在这里更新)

on_trade_executed(trade: Trade):
  company = economy_engine.get_company(trade.symbol)
  
  // 更新显示价格为最后成交价
  company.last_trade_price = trade.execution_price
  company.last_trade_time = now()
```

### UI显示逻辑

```
get_display_price(symbol: Symbol) -> float:
  company = get_company(symbol)
  
  // 主显示价格 = 最后成交价
  if company.last_trade_time > now() - 60:  // 1分钟内有成交
    return company.last_trade_price
  else:
    // 长时间无成交，显示理论价格
    return company.fair_price
```

## 修正 3: 行情延迟完整实现

### 问题
订单有延迟但行情无延迟，玩家可以"未来交易"。

### 解决方案

```
MarketDataSnapshot {
  symbol: Symbol
  price: float
  volume: int
  bid: float
  ask: float
  timestamp: Timestamp  // 数据生成时间
}

broadcast_market_data(symbol: Symbol):
  snapshot = MarketDataSnapshot {
    symbol: symbol,
    price: get_display_price(symbol),
    volume: get_volume(symbol),
    bid: get_best_bid(symbol),
    ask: get_best_ask(symbol),
    timestamp: now()
  }
  
  for player in room.players:
    // 应用玩家的行情延迟
    latency = latency_engine.get_player_latency(player.id)
    
    delayed_snapshot = {
      data: snapshot,
      client_receive_time: snapshot.timestamp + latency
    }
    
    player.send_delayed(delayed_snapshot)

// 客户端看到的是延迟后的快照
// 客户端显示: snapshot.timestamp (不是当前时间)
```

## 修正 4: 事件modifier统一过期

### 问题
sentiment modifier过期但volatility不过期，导致波动率累积。

### 解决方案

```
EventModifier {
  sentiment_delta: float
  volatility_delta: float
  liquidity_delta: float
  expire_time: Timestamp
}

Company {
  base_sentiment: float
  base_volatility: float
  base_liquidity: float
  
  active_modifiers: List<EventModifier>
  
  get_effective_sentiment() -> float:
    total = base_sentiment
    for modifier in active_modifiers:
      if modifier.expire_time > now():
        total += modifier.sentiment_delta
    return clamp(total, -30, 30)
  
  get_effective_volatility() -> float:
    total = base_volatility
    for modifier in active_modifiers:
      if modifier.expire_time > now():
        total += modifier.volatility_delta
    return max(total, 0.001)
  
  cleanup_expired_modifiers():
    current_time = now()
    active_modifiers = [m for m in active_modifiers if m.expire_time > current_time]
}

EventEngine {
  apply_news_event(news: NewsOutput):
    modifier = EventModifier {
      sentiment_delta: news.sentiment * news.credibility,
      volatility_delta: news.volatility_impact,
      liquidity_delta: 0,
      expire_time: now() + 60  // 60秒后自动过期
    }
    
    for company in get_sector_companies(news.sector):
      company.active_modifiers.append(modifier)
  
  on_macro_cycle():
    // 清理所有公司的过期modifier
    for company in economy_engine.companies:
      company.cleanup_expired_modifiers()
}
```

## 修正 5: 做市商库存控制正确逻辑

### 问题
库存过多时拉宽spread，反而更难成交。

### 解决方案

```
provide_liquidity(symbol: Symbol):
  company = economy_engine.get_company(symbol)
  order_book = exchange_engine.get_order_book(symbol)
  
  // 计算公允价格
  fair_price = company.fair_price
  
  // 计算基础价差
  volatility = company.get_effective_volatility()
  base_spread = fair_price * volatility * config.spread_factor
  
  // 库存管理
  current_position = positions.get(symbol, 0)
  target_position = 0
  inventory_skew = (current_position - target_position) / config.max_inventory
  
  // 核心：移动中轴价格，不只是拉宽spread
  mid_price_adjustment = -inventory_skew * fair_price * config.skew_factor
  adjusted_mid = fair_price + mid_price_adjustment
  
  // 库存过多时：
  // - 降低中轴价格(更便宜)
  // - 卖价更激进(降低更多)
  // - 买价更保守(降低较少)
  
  if inventory_skew > 0:  // 库存过多
    bid_price = adjusted_mid - base_spread * 0.6  // 买价保守
    ask_price = adjusted_mid + base_spread * 0.4  // 卖价激进
  elif inventory_skew < 0:  // 库存不足
    bid_price = adjusted_mid - base_spread * 0.4  // 买价激进
    ask_price = adjusted_mid + base_spread * 0.6  // 卖价保守
  else:  // 库存平衡
    bid_price = adjusted_mid - base_spread / 2
    ask_price = adjusted_mid + base_spread / 2
  
  // 提交做市订单
  submit_mm_orders(symbol, bid_price, ask_price)
```

## 修正 6: AI订单速率限制统一

### 问题
AI可以通过batch_actions绕过速率限制。

### 解决方案

```
ExchangeEngine {
  rate_limiter: RateLimiter
  
  submit_order(order: Order) -> Result<OrderId, OrderError>:
    // 统一的速率限制入口(对所有actor)
    actor_id = get_actor_id(order.player_id)
    
    if not rate_limiter.check_rate(actor_id):
      return Err(RATE_LIMIT_EXCEEDED)
    
    // ... 其余流程
    
    rate_limiter.record_order(actor_id)
    return Ok(order_id)
  
  get_actor_id(player_id: PlayerId) -> ActorId:
    // 玩家和AI都映射到统一的actor_id
    if is_ai_fund(player_id):
      return f"ai_fund:{player_id}"
    else:
      return f"player:{player_id}"
}

AIOrchestrator {
  convert_ai_actions_to_orders(fund: FundAgent, actions: List[FundAction]):
    orders = []
    
    for action in actions:
      order = Order {
        player_id: fund.id,  // AI的ID
        symbol: action.symbol,
        side: action.type,
        quantity: action.quantity,
        type: LIMIT,
        price: estimate_price(action)
      }
      
      // 每个订单都会经过速率限制检查
      result = exchange_engine.submit_order(order)
      
      if result.is_err() and result.error == RATE_LIMIT_EXCEEDED:
        log_warning(f"AI {fund.id} hit rate limit")
        break  // 停止提交更多订单
      
      if result.is_ok():
        orders.append(result.unwrap())
    
    return orders
}
```

## 修正 7: Redis订单簿生产级结构

### 问题
单个ZSET的score精度不足以保证时间优先。

### 解决方案

```
// 两层结构：价格层级 + 时间队列

// 价格层级(ZSET)
orderbook:{symbol}:bids:levels -> ZSET<price, price>
orderbook:{symbol}:asks:levels -> ZSET<price, price>

// 每个价格的订单队列(LIST，FIFO)
orderbook:{symbol}:bids:queue:{price} -> LIST<order_id>
orderbook:{symbol}:asks:queue:{price} -> LIST<order_id>

// 订单详情
order:{order_id} -> Order (JSON)

OrderBook {
  add_order(order_id: OrderId, order: Order):
    if order.side == BUY:
      // 添加价格层级
      redis.zadd(f"orderbook:{symbol}:bids:levels", order.price, order.price)
      
      // 添加到该价格的队列尾部(FIFO)
      redis.rpush(f"orderbook:{symbol}:bids:queue:{order.price}", order_id)
    else:
      redis.zadd(f"orderbook:{symbol}:asks:levels", order.price, order.price)
      redis.rpush(f"orderbook:{symbol}:asks:queue:{order.price}", order_id)
    
    // 存储订单详情
    redis.set(f"order:{order_id}", json.dumps(order))
  
  get_best_bid() -> Optional<Order>:
    // 获取最高买价
    prices = redis.zrevrange("orderbook:{symbol}:bids:levels", 0, 0)
    if not prices:
      return None
    
    best_price = prices[0]
    
    // 获取该价格的第一个订单(时间最早)
    order_id = redis.lindex(f"orderbook:{symbol}:bids:queue:{best_price}", 0)
    
    return get_order(order_id)
  
  remove_order(order_id: OrderId):
    order = get_order(order_id)
    
    // 从队列中移除
    redis.lrem(f"orderbook:{symbol}:{order.side}:queue:{order.price}", 1, order_id)
    
    // 如果该价格队列为空，移除价格层级
    queue_length = redis.llen(f"orderbook:{symbol}:{order.side}:queue:{order.price}")
    if queue_length == 0:
      redis.zrem(f"orderbook:{symbol}:{order.side}:levels", order.price)
}
```

## 修正 8: AI记忆压缩和衰减

### 问题
即使过滤，长期运行仍会线性增长。

### 解决方案

```
VectorDatabase {
  memory_compaction_interval: int = 3600  // 每小时压缩一次
  last_compaction_time: Timestamp = 0
  
  store(agent_id: str, memory: Memory):
    // 只存储重要记忆
    if not should_store_memory(memory):
      return
    
    // 存储到向量数据库
    embedding = embed(memory)
    
    document = {
      agent_id: agent_id,
      timestamp: now(),
      embedding: embedding,
      data: memory,
      importance: calculate_importance(memory)
    }
    
    vector_db.insert("ai_memories", document)
    
    // 定期压缩
    if now() - last_compaction_time > memory_compaction_interval:
      compact_memories(agent_id)
      last_compaction_time = now()
  
  compact_memories(agent_id: str):
    // 1. 获取所有记忆
    all_memories = vector_db.query(
      collection="ai_memories",
      filter={"agent_id": agent_id}
    )
    
    // 2. 按时间分组(每周一组)
    grouped = group_by_week(all_memories)
    
    for week, memories in grouped.items():
      if len(memories) < 10:
        continue  // 记忆太少，不压缩
      
      // 3. 合并相似记忆
      clusters = cluster_similar_memories(memories, threshold=0.9)
      
      for cluster in clusters:
        if len(cluster) > 1:
          // 保留最重要的，删除其他
          cluster.sort(key=lambda m: m.importance, reverse=True)
          keep = cluster[0]
          delete = cluster[1:]
          
          for memory in delete:
            vector_db.delete("ai_memories", memory.id)
    
    // 4. 删除低重要性的旧记忆
    old_threshold = now() - 30 * 86400  // 30天前
    
    old_memories = vector_db.query(
      collection="ai_memories",
      filter={
        "agent_id": agent_id,
        "timestamp": {"$lt": old_threshold},
        "importance": {"$lt": 0.3}
      }
    )
    
    for memory in old_memories:
      vector_db.delete("ai_memories", memory.id)
  
  calculate_importance(memory: Memory) -> float:
    importance = 0.0
    
    // 大幅收益/亏损
    if abs(memory.outcome.returns) > 0.1:
      importance += 0.5
    
    // 极端决策
    if memory.decision.is_extreme():
      importance += 0.3
    
    // 崩盘期间
    if memory.market_phase == "crash":
      importance += 0.2
    
    return min(importance, 1.0)
}
```

## 修正 9: 公司破产渐进式处理

### 问题
直接退市导致指数暴跌和ETF爆炸。

### 解决方案

```
CompanyStatus {
  HEALTHY,
  DISTRESSED,
  HALTED,  // 新增：交易暂停
  DELISTING_PENDING,  // 新增：退市准备
  DELISTING_WARNING,
  BANKRUPT
}

EconomyEngine {
  handle_company_status_change(company: Company):
    match company.status:
      DISTRESSED:
        broadcast_warning(company, "Financial distress")
      
      HALTED:
        // 暂停交易
        exchange_engine.halt_trading(company.symbol)
        broadcast_alert(company, "Trading halted")
      
      DELISTING_PENDING:
        // 开始退市流程
        start_delisting_process(company)
      
      BANKRUPT:
        complete_delisting(company)
  
  start_delisting_process(company: Company):
    // 1. 强制平仓衍生品
    close_all_derivatives(company.symbol)
    
    // 2. 通知指数提供商
    notify_index_providers(company.symbol)
    
    // 3. 给玩家30天退出期
    company.delisting_date = now() + 30 * 86400
    
    // 4. 价格逐步归零(每天-10%)
    schedule_gradual_price_decline(company)
  
  complete_delisting(company: Company):
    // 1. 最终清算
    final_price = company.display_price * 0.1  // 残值10%
    
    // 2. 强制平仓所有持仓
    for player in get_shareholders(company.symbol):
      position = player.positions[company.symbol]
      player.cash += position * final_price
      player.positions[company.symbol] = 0
      
      notify_player(player.id, f"{company.symbol} delisted, liquidated at {final_price}")
    
    // 3. 从指数中移除(缓慢)
    remove_from_indices_gradually(company.symbol)
    
    // 4. 清空订单簿
    exchange_engine.clear_order_book(company.symbol)
    
    // 5. 标记为已退市
    company.status = BANKRUPT
}
```

## 修正 10: Kyle Impact只在成交时计算

### 问题
在撮合和MicroTick都计算impact，导致双重冲击。

### 解决方案

```
// 移除MicroTick中的impact计算
update_price(symbol: Symbol, book: OrderBook):
  company = economy_engine.get_company(symbol)
  macro_state = macro_engine.get_state()
  
  // 只计算理论价格，不包含impact
  order_imbalance = book.calculate_order_imbalance()
  liquidity = book.total_depth()
  sentiment = company.get_effective_sentiment()
  intrinsic_value = company.intrinsic_value
  current_fair_price = company.fair_price
  mean_reversion = 0.001
  macro_factor = macro_state.interest_rate * -0.0002
  noise = random_normal(0, 0.0001)
  
  // 价格变动公式(不包含impact)
  price_change = (
    order_imbalance * calculate_liquidity_factor(liquidity) +
    sentiment * 0.0005 +
    (intrinsic_value - current_fair_price) * mean_reversion +
    macro_factor +
    noise
  )
  
  company.fair_price = current_fair_price * (1 + price_change)
  
  // 显示价格不在这里更新

// Impact只在成交时计算
OrderBook {
  match_limit_orders() -> List<Trade>:
    trades = []
    
    while bids.max_price() >= asks.min_price():
      bid = bids.max_price_order()
      ask = asks.min_price_order()
      
      quantity = min(bid.quantity, ask.quantity)
      base_price = ask.price
      
      // 只在这里计算Kyle impact
      liquidity = self.total_depth()
      volatility = get_company(self.symbol).get_effective_volatility()
      kyle_lambda = calculate_kyle_lambda(liquidity, volatility)
      market_impact = kyle_lambda * (quantity / sqrt(liquidity))
      
      // 最终成交价
      execution_price = base_price * (1 + market_impact)
      
      trades.append(Trade{
        buyer_id: bid.player_id,
        seller_id: ask.player_id,
        symbol: self.symbol,
        base_price: base_price,
        market_impact: market_impact,
        execution_price: execution_price,
        quantity: quantity,
        timestamp: now()
      })
      
      bid.quantity -= quantity
      ask.quantity -= quantity
      
      if bid.quantity == 0: bids.remove(bid)
      if ask.quantity == 0: asks.remove(ask)
    
    return trades
}
```

## 总结

这10个修正确保了系统达到生产级交易所标准：

1. ✅ 清算防穿仓 - 使用最终价格检查，worst-case预留
2. ✅ 价格模型分离 - fair_price vs last_trade_price
3. ✅ 行情延迟同步 - 客户端看到延迟快照
4. ✅ 事件modifier统一 - 所有modifier自动过期
5. ✅ 做市商库存正确 - 移动中轴+非对称spread
6. ✅ AI速率限制统一 - 所有订单经过同一入口
7. ✅ Redis订单簿生产级 - 两层结构保证时间优先
8. ✅ AI记忆压缩 - 合并相似+删除低重要性
9. ✅ 破产渐进式 - HALTED → DELISTING_PENDING → BANKRUPT
10. ✅ Kyle impact单点 - 只在成交时计算

系统现在具备：
- 资金安全性(防穿仓)
- 价格一致性(成交价=显示价)
- 公平性(延迟同步)
- 稳定性(渐进式破产)
- 可扩展性(记忆压缩)
- 真实性(生产级订单簿)

## 最终修正(生产级细节)

### 修正 11: 批量原子清算防并发穿仓

**问题**: 同一玩家并发成交多笔，每笔独立检查导致总现金为负。

**解决方案**:

```
ClearingEngine {
  pending_settlements: Map<PlayerId, List<Trade>>
  settlement_lock: Map<PlayerId, Lock>
  
  settle_trade(trade: Trade, final_price: float):
    buyer_id = trade.buyer_id
    seller_id = trade.seller_id
    
    // 获取锁，防止并发
    with settlement_lock[buyer_id], settlement_lock[seller_id]:
      // 批量结算该玩家的所有待结算交易
      settle_player_trades_atomic(buyer_id)
      settle_player_trades_atomic(seller_id)
  
  settle_player_trades_atomic(player_id: PlayerId):
    trades = pending_settlements.get(player_id, [])
    if not trades:
      return
    
    player = get_player(player_id)
    
    // 聚合所有需求
    total_cash_required = 0
    total_cash_received = 0
    position_changes = {}
    
    for trade in trades:
      if trade.buyer_id == player_id:
        cost = trade.execution_price * trade.quantity * (1 + fee_rate)
        total_cash_required += cost
        position_changes[trade.symbol] = position_changes.get(trade.symbol, 0) + trade.quantity
      
      if trade.seller_id == player_id:
        revenue = trade.execution_price * trade.quantity * (1 - fee_rate)
        total_cash_received += revenue
        position_changes[trade.symbol] = position_changes.get(trade.symbol, 0) - trade.quantity
    
    // 一次性检查
    net_cash_change = total_cash_received - total_cash_required
    final_cash = player.cash + net_cash_change
    
    if final_cash < 0:
      log_error(f"Atomic settlement failed for {player_id}: insufficient funds")
      // 回滚所有交易
      for trade in trades:
        cancel_trade(trade)
      return
    
    // 一次性更新
    player.cash = final_cash
    for symbol, change in position_changes.items():
      player.positions[symbol] = player.positions.get(symbol, 0) + change
    
    // 清空待结算队列
    pending_settlements[player_id] = []
    
    // 记录到事件日志
    event_log.append(BatchSettlementEvent{player_id, trades, timestamp: now()})
}
```

### 修正 12: UI价格平滑过渡

**问题**: 1分钟无成交后直接切换到fair_price，造成"幽灵跳价"。

**解决方案**:

```
Company {
  last_trade_price: float
  last_trade_time: Timestamp
  fair_price: float
  
  get_display_price() -> float:
    time_since_trade = now() - last_trade_time
    
    if time_since_trade < 60:
      // 最近有成交，显示成交价
      return last_trade_price
    
    // 长时间无成交，平滑过渡到理论价格
    inactivity_seconds = time_since_trade - 60
    max_transition_time = 300  // 5分钟完全过渡
    
    transition_factor = min(inactivity_seconds / max_transition_time, 1.0)
    
    // 线性插值
    display_price = lerp(last_trade_price, fair_price, transition_factor)
    
    return display_price
  
  get_price_metadata() -> PriceMetadata:
    time_since_trade = now() - last_trade_time
    
    if time_since_trade < 60:
      return PriceMetadata{
        type: "TRADE",
        confidence: 1.0,
        staleness: 0
      }
    else:
      staleness = min((time_since_trade - 60) / 300, 1.0)
      return PriceMetadata{
        type: "THEORETICAL",
        confidence: 1.0 - staleness * 0.5,
        staleness: staleness
      }
}

// UI显示
display_price_with_indicator(company: Company):
  price = company.get_display_price()
  metadata = company.get_price_metadata()
  
  if metadata.type == "THEORETICAL":
    // 显示价格 + 理论价格标记
    display(f"{price} (T)")
  else:
    display(f"{price}")
```

### 修正 13: 延迟所有盘口数据流

**问题**: 只延迟快照，盘口变化和成交流未延迟。

**解决方案**:

```
MarketDataStream {
  SNAPSHOT,  // 完整快照
  ORDER_BOOK_DELTA,  // 盘口变化
  TRADE,  // 成交
  VOLUME_UPDATE  // 成交量更新
}

RoomServer {
  broadcast_market_event(event: MarketEvent):
    for player in players:
      latency = latency_engine.get_player_latency(player.id)
      
      delayed_event = DelayedMarketEvent {
        event: event,
        server_timestamp: now(),
        client_receive_time: now() + latency
      }
      
      player.send_delayed(delayed_event)
  
  on_order_book_change(symbol: Symbol, delta: OrderBookDelta):
    event = MarketEvent {
      type: ORDER_BOOK_DELTA,
      symbol: symbol,
      data: delta
    }
    broadcast_market_event(event)
  
  on_trade_executed(trade: Trade):
    event = MarketEvent {
      type: TRADE,
      symbol: trade.symbol,
      data: trade
    }
    broadcast_market_event(event)
}

// 客户端重建盘口
ClientOrderBook {
  apply_delayed_event(event: DelayedMarketEvent):
    // 只在client_receive_time时应用
    if now() < event.client_receive_time:
      schedule_for_later(event)
      return
    
    match event.event.type:
      SNAPSHOT:
        rebuild_order_book(event.event.data)
      ORDER_BOOK_DELTA:
        apply_delta(event.event.data)
      TRADE:
        update_last_price(event.event.data)
}
```

### 修正 14: Event Modifier实时失效

**问题**: 依赖cleanup导致modifier实际持续时间不准确。

**解决方案**:

```
Company {
  active_modifiers: List<EventModifier>
  
  get_effective_sentiment() -> float:
    current_time = now()
    total = base_sentiment
    
    // 实时过滤过期modifier
    for modifier in active_modifiers:
      if modifier.expire_time > current_time:
        total += modifier.sentiment_delta
    
    return clamp(total, -30, 30)
  
  get_effective_volatility() -> float:
    current_time = now()
    total = base_volatility
    
    for modifier in active_modifiers:
      if modifier.expire_time > current_time:
        total += modifier.volatility_delta
    
    return max(total, 0.001)
  
  // cleanup只负责内存释放，不影响逻辑
  cleanup_expired_modifiers():
    current_time = now()
    active_modifiers = [m for m in active_modifiers if m.expire_time > current_time]
}

// 定期清理(不影响实时逻辑)
EconomyEngine {
  on_minute_cycle():
    for company in companies:
      company.cleanup_expired_modifiers()
}
```

### 修正 15: 做市商库存Skew限制

**问题**: position超过max_inventory导致超线性偏移。

**解决方案**:

```
provide_liquidity(symbol: Symbol):
  company = economy_engine.get_company(symbol)
  fair_price = company.fair_price
  
  // 计算库存偏斜(限制在[-1, 1])
  current_position = positions.get(symbol, 0)
  target_position = 0
  raw_skew = (current_position - target_position) / config.max_inventory
  inventory_skew = clamp(raw_skew, -1.0, 1.0)
  
  // 如果超过max_inventory，触发强制平仓
  if abs(raw_skew) > 1.0:
    log_warning(f"MM inventory exceeded limit for {symbol}: {current_position}")
    trigger_emergency_liquidation(symbol, current_position - target_position)
  
  // 计算价格调整
  volatility = company.get_effective_volatility()
  base_spread = fair_price * volatility * config.spread_factor
  
  mid_price_adjustment = -inventory_skew * fair_price * config.skew_factor
  adjusted_mid = fair_price + mid_price_adjustment
  
  // 非对称spread
  if inventory_skew > 0:
    bid_price = adjusted_mid - base_spread * 0.6
    ask_price = adjusted_mid + base_spread * 0.4
  elif inventory_skew < 0:
    bid_price = adjusted_mid - base_spread * 0.4
    ask_price = adjusted_mid + base_spread * 0.6
  else:
    bid_price = adjusted_mid - base_spread / 2
    ask_price = adjusted_mid + base_spread / 2
  
  submit_mm_orders(symbol, bid_price, ask_price)

trigger_emergency_liquidation(symbol: Symbol, excess_position: int):
  // 紧急平仓超额库存
  if excess_position > 0:
    // 库存过多，激进卖出
    aggressive_sell_price = get_best_bid(symbol) * 0.99
    submit_order(Order{
      player_id: MARKET_MAKER_ID,
      symbol: symbol,
      side: SELL,
      type: LIMIT,
      quantity: abs(excess_position),
      price: aggressive_sell_price
    })
  else:
    // 库存不足，激进买入
    aggressive_buy_price = get_best_ask(symbol) * 1.01
    submit_order(Order{
      player_id: MARKET_MAKER_ID,
      symbol: symbol,
      side: BUY,
      type: LIMIT,
      quantity: abs(excess_position),
      price: aggressive_buy_price
    })
```

### 修正 16: Redis订单簿删除优化

**问题**: LREM是O(n)操作，大量订单时性能差。

**解决方案**:

```
// 方案1: 标记删除(推荐)
Order {
  id: OrderId
  status: OrderStatus  // ACTIVE, CANCELLED, FILLED
  ...
}

OrderBook {
  add_order(order_id: OrderId, order: Order):
    // 添加到队列
    redis.rpush(f"orderbook:{symbol}:{side}:queue:{price}", order_id)
    
    // 存储订单(包含状态)
    order.status = ACTIVE
    redis.set(f"order:{order_id}", json.dumps(order))
  
  cancel_order(order_id: OrderId):
    // 只标记状态，不从队列删除
    order = get_order(order_id)
    order.status = CANCELLED
    redis.set(f"order:{order_id}", json.dumps(order))
  
  get_best_bid() -> Optional<Order>:
    prices = redis.zrevrange("orderbook:{symbol}:bids:levels", 0, 0)
    if not prices:
      return None
    
    best_price = prices[0]
    
    // 跳过已取消的订单
    while true:
      order_id = redis.lindex(f"orderbook:{symbol}:bids:queue:{best_price}", 0)
      if not order_id:
        // 该价格队列为空，移除价格层级
        redis.zrem("orderbook:{symbol}:bids:levels", best_price)
        break
      
      order = get_order(order_id)
      
      if order.status == ACTIVE:
        return order
      else:
        // 跳过已取消/已成交的订单
        redis.lpop(f"orderbook:{symbol}:bids:queue:{best_price}")
  
  // 定期清理已取消的订单
  cleanup_cancelled_orders(symbol: Symbol):
    for side in [BUY, SELL]:
      prices = redis.zrange(f"orderbook:{symbol}:{side}:levels", 0, -1)
      
      for price in prices:
        queue_key = f"orderbook:{symbol}:{side}:queue:{price}"
        
        // 重建队列，只保留活跃订单
        all_order_ids = redis.lrange(queue_key, 0, -1)
        active_order_ids = []
        
        for order_id in all_order_ids:
          order = get_order(order_id)
          if order.status == ACTIVE:
            active_order_ids.append(order_id)
        
        // 替换队列
        redis.delete(queue_key)
        if active_order_ids:
          redis.rpush(queue_key, *active_order_ids)
        else:
          redis.zrem(f"orderbook:{symbol}:{side}:levels", price)
}

// 方案2: Hash索引(更复杂但更快)
// 使用额外的hash维护order_id -> (price, position)映射
// 删除时O(1)定位并删除
```

### 修正 17: AI记忆Summary而非删除

**问题**: 删除记忆导致AI"人格断层"。

**解决方案**:

```
VectorDatabase {
  compact_memories(agent_id: str):
    all_memories = vector_db.query(
      collection="ai_memories",
      filter={"agent_id": agent_id}
    )
    
    grouped = group_by_week(all_memories)
    
    for week, memories in grouped.items():
      if len(memories) < 10:
        continue
      
      // 聚类相似记忆
      clusters = cluster_similar_memories(memories, threshold=0.9)
      
      for cluster in clusters:
        if len(cluster) > 1:
          // 不删除，而是生成summary
          summary_memory = generate_summary_memory(cluster)
          
          // 存储summary
          vector_db.insert("ai_memories", summary_memory)
          
          // 标记原始记忆为已归档
          for memory in cluster:
            memory.archived = true
            memory.summary_id = summary_memory.id
            vector_db.update("ai_memories", memory)
  
  generate_summary_memory(cluster: List<Memory]) -> Memory:
    // 提取关键信息
    avg_returns = mean([m.outcome.returns for m in cluster])
    common_strategy = most_common([m.decision.strategy for m in cluster])
    time_range = (min([m.timestamp for m in cluster]), 
                  max([m.timestamp for m in cluster]))
    
    // 生成summary文本
    summary_text = f"""
    Period: {time_range[0]} to {time_range[1]}
    Strategy: {common_strategy}
    Average Returns: {avg_returns:.2%}
    Number of decisions: {len(cluster)}
    Key learnings: {extract_key_learnings(cluster)}
    """
    
    // 生成summary embedding(平均所有记忆的embedding)
    summary_embedding = mean([m.embedding for m in cluster])
    
    return Memory {
      agent_id: cluster[0].agent_id,
      timestamp: time_range[1],
      embedding: summary_embedding,
      data: {
        type: "summary",
        summary_text: summary_text,
        original_count: len(cluster),
        avg_returns: avg_returns
      },
      importance: max([m.importance for m in cluster]),
      is_summary: true
    }
  
  retrieve_filtered(agent_id: str, current_state: JSON, top_k: int = 5):
    // 检索时优先使用summary
    candidates = similarity_search(
      collection="ai_memories",
      query_vector=embed(current_state),
      filter={
        "agent_id": agent_id,
        "archived": false  // 不检索已归档的原始记忆
      },
      limit=top_k * 2
    )
    
    // 应用衰减并返回
    return apply_decay_and_rank(candidates, top_k)
}
```

### 修正 18: 退市期防套利

**问题**: 每天-10%价格下跌可被无风险套利。

**解决方案**:

```
EconomyEngine {
  start_delisting_process(company: Company):
    company.status = DELISTING_PENDING
    company.delisting_date = now() + 30 * 86400
    
    // 实施退市期限制
    apply_delisting_restrictions(company)
    
    // 价格随机游走下跌(不可预测)
    schedule_stochastic_price_decline(company)
  
  apply_delisting_restrictions(company: Company):
    restrictions = DelistingRestrictions {
      // 禁止新开空头
      allow_new_short: false,
      
      // 提高保证金要求
      margin_requirement: 0.5,  // 50%保证金
      
      // 降低流动性
      max_position_size: 100,  // 限制单笔最大数量
      
      // 提高交易成本
      fee_multiplier: 3.0  // 3倍手续费
    }
    
    exchange_engine.set_symbol_restrictions(company.symbol, restrictions)
  
  schedule_stochastic_price_decline(company: Company):
    // 使用随机游走模型，不可预测
    // 每天下跌5-15%，随机波动
    
    for day in range(30):
      schedule_task(day * 86400, lambda: {
        daily_decline = random_uniform(0.05, 0.15)
        volatility = random_normal(0, 0.05)
        
        company.fair_price *= (1 - daily_decline + volatility)
        company.fair_price = max(company.fair_price, 0.01)
        
        broadcast_price_update(company)
      })
}

ExchangeEngine {
  submit_order(order: Order):
    // 检查退市限制
    restrictions = get_symbol_restrictions(order.symbol)
    
    if restrictions:
      // 禁止新开空头
      if order.side == SELL and not restrictions.allow_new_short:
        current_position = get_player(order.player_id).positions.get(order.symbol, 0)
        if order.quantity > current_position:
          return Err(SHORT_SELLING_RESTRICTED)
      
      // 限制订单大小
      if order.quantity > restrictions.max_position_size:
        return Err(ORDER_SIZE_EXCEEDED)
      
      // 提高手续费
      order.fee_rate *= restrictions.fee_multiplier
    
    // 继续正常流程
    ...
}
```

### 修正 19: Kyle Impact方向性

**问题**: 买卖单都推高价格。

**解决方案**:

```
OrderBook {
  match_limit_orders() -> List<Trade>:
    trades = []
    
    while bids.max_price() >= asks.min_price():
      bid = bids.max_price_order()
      ask = asks.min_price_order()
      
      quantity = min(bid.quantity, ask.quantity)
      base_price = ask.price
      
      // 计算Kyle impact(带方向)
      liquidity = self.total_depth()
      volatility = get_company(self.symbol).get_effective_volatility()
      kyle_lambda = calculate_kyle_lambda(liquidity, volatility)
      
      // 买单推高价格(+impact)，卖单压低价格(-impact)
      // 这里是买单成交(taker是买方)
      impact_direction = +1  // 买单
      market_impact = kyle_lambda * (quantity / sqrt(liquidity)) * impact_direction
      
      execution_price = base_price * (1 + market_impact)
      
      trades.append(Trade{
        buyer_id: bid.player_id,
        seller_id: ask.player_id,
        symbol: self.symbol,
        base_price: base_price,
        market_impact: market_impact,
        execution_price: execution_price,
        quantity: quantity,
        side: BUY,  // 记录方向
        timestamp: now()
      })
      
      bid.quantity -= quantity
      ask.quantity -= quantity
      
      if bid.quantity == 0: bids.remove(bid)
      if ask.quantity == 0: asks.remove(ask)
    
    return trades
  
  match_market_order(order: Order) -> List<Trade>:
    trades = []
    remaining = order.quantity
    
    if order.side == BUY:
      // 买单吃asks
      while remaining > 0 and asks.has_orders():
        ask = asks.min_price_order()
        fill_quantity = min(remaining, ask.quantity)
        
        // 买单: +impact
        impact_direction = +1
        market_impact = calculate_impact(fill_quantity, impact_direction)
        execution_price = ask.price * (1 + market_impact)
        
        trades.append(create_trade(order, ask, execution_price, fill_quantity, BUY))
        
        remaining -= fill_quantity
        ask.quantity -= fill_quantity
        if ask.quantity == 0: asks.remove(ask)
    
    else:  // SELL
      // 卖单吃bids
      while remaining > 0 and bids.has_orders():
        bid = bids.max_price_order()
        fill_quantity = min(remaining, bid.quantity)
        
        // 卖单: -impact
        impact_direction = -1
        market_impact = calculate_impact(fill_quantity, impact_direction)
        execution_price = bid.price * (1 + market_impact)
        
        trades.append(create_trade(bid, order, execution_price, fill_quantity, SELL))
        
        remaining -= fill_quantity
        bid.quantity -= fill_quantity
        if bid.quantity == 0: bids.remove(bid)
    
    return trades
}
```

### 修正 20: 全局事件序列器

**问题**: 不同客户端看到不同的事件顺序。

**解决方案**:

```
EventSequencer {
  sequence_number: AtomicInt64 = 0
  event_log: AppendOnlyLog
  
  publish_event(event: SystemEvent) -> SequencedEvent:
    // 分配全局唯一序列号
    seq = sequence_number.fetch_add(1)
    
    sequenced_event = SequencedEvent {
      sequence: seq,
      timestamp: now(),
      event: event
    }
    
    // 写入事件日志
    event_log.append(sequenced_event)
    
    // 广播给所有订阅者
    broadcast_to_subscribers(sequenced_event)
    
    return sequenced_event
  
  subscribe(subscriber: EventSubscriber):
    // 订阅者接收所有事件(按序列号顺序)
    subscribers.append(subscriber)
}

RoomServer {
  event_sequencer: EventSequencer
  
  on_trade_executed(trade: Trade):
    event = SystemEvent {
      type: TRADE_EXECUTED,
      data: trade
    }
    event_sequencer.publish_event(event)
  
  on_price_updated(symbol: Symbol, price: float):
    event = SystemEvent {
      type: PRICE_UPDATED,
      data: {symbol, price}
    }
    event_sequencer.publish_event(event)
  
  on_macro_change(change: MacroChange):
    event = SystemEvent {
      type: MACRO_CHANGE,
      data: change
    }
    event_sequencer.publish_event(event)
  
  on_ai_action(agent_id: str, action: AIAction):
    event = SystemEvent {
      type: AI_ACTION,
      data: {agent_id, action}
    }
    event_sequencer.publish_event(event)
}

// 客户端重建状态
ClientStateManager {
  last_processed_sequence: int64 = 0
  pending_events: PriorityQueue<SequencedEvent>
  
  on_receive_event(event: SequencedEvent):
    // 加入优先队列(按序列号排序)
    pending_events.push(event)
    
    // 按序处理事件
    process_pending_events()
  
  process_pending_events():
    while pending_events.peek().sequence == last_processed_sequence + 1:
      event = pending_events.pop()
      
      // 应用事件到本地状态
      apply_event(event)
      
      last_processed_sequence = event.sequence
  
  apply_event(event: SequencedEvent):
    match event.event.type:
      TRADE_EXECUTED:
        update_order_book(event.event.data)
        update_last_price(event.event.data)
      PRICE_UPDATED:
        update_display_price(event.event.data)
      MACRO_CHANGE:
        update_macro_state(event.event.data)
      AI_ACTION:
        log_ai_action(event.event.data)
}
```

## 最终总结

系统现在包含所有生产级交易所的关键组件：

**核心交易**:
- ✅ 批量原子清算(防并发穿仓)
- ✅ 方向性Kyle impact
- ✅ 生产级Redis订单簿(标记删除)
- ✅ 全局事件序列器(一致性保证)

**价格和行情**:
- ✅ 价格平滑过渡(防幽灵跳价)
- ✅ 完整延迟模型(所有数据流)
- ✅ 理论价vs成交价分离

**风险和稳定性**:
- ✅ 做市商库存限制+紧急平仓
- ✅ 渐进式破产+防套利
- ✅ Event modifier实时失效

**AI和记忆**:
- ✅ 记忆summary(防人格断层)
- ✅ 记忆压缩+衰减

系统已达到可投入生产的标准。

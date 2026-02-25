# 需求文档

## 简介

AMstock是一款AI驱动的金融生态模拟器游戏，通过LLM集群模拟真实的金融市场行为，包括中央银行、政府、机构投资者、新闻媒体、社交情绪等多层次AI代理。系统采用时间压缩机制(10秒=1小时)，让玩家在加速的虚拟金融世界中进行投资决策。

## 术语表

- **System**: AMstock游戏系统
- **Player**: 游戏玩家
- **AI_Agent**: AI代理(包括CentralBankGPT、GovernmentGPT、FundGPT等)
- **Exchange_Engine**: 交易所引擎
- **Macro_Engine**: 宏观经济引擎
- **AI_Orchestrator**: AI调度器
- **Event_Engine**: 事件引擎
- **Economy_Engine**: 经济引擎
- **Room_Server**: 房间服务器
- **Gateway**: 网关服务器
- **Order_Book**: 订单簿
- **MicroTick**: 微时间刻度(0.5秒)
- **TradeCycle**: 交易周期(2秒)
- **MacroCycle**: 宏观周期(10秒)
- **DayCycle**: 日周期(240秒)
- **WeekCycle**: 周周期(1200秒)
- **MonthCycle**: 月周期(7200秒)
- **Company**: 公司实体
- **Fund**: 基金实体
- **Intrinsic_Value**: 内在价值
- **Sentiment**: 市场情绪
- **LOB**: 限价订单簿(Limit Order Book)

## 需求

### 需求 1: 时间压缩系统

**用户故事:** 作为玩家，我希望游戏时间以加速方式运行，这样我可以在短时间内体验完整的市场周期。

#### 验收标准

1. THE System SHALL 以10秒现实时间等于1小时游戏时间的比率运行
2. WHEN 系统运行时，THE System SHALL 按照以下时间刻度执行不同操作：MicroTick(0.5秒)用于撮合交易、TradeCycle(2秒)用于机构AI交易、MacroCycle(10秒)用于宏观事件、DayCycle(240秒)用于财报、WeekCycle(1200秒)用于行业轮动、MonthCycle(7200秒)用于经济周期
3. THE System SHALL 维护所有时间刻度的同步执行
4. WHEN 时间刻度触发时，THE System SHALL 在指定的时间容差内(±50ms)执行相应操作

### 需求 2: 交易所引擎

**用户故事:** 作为玩家，我希望系统提供真实的订单簿和价格发现机制，这样我的交易体验接近真实市场。

#### 验收标准

1. WHEN 玩家或AI提交订单时，THE Exchange_Engine SHALL 将订单添加到对应股票的限价订单簿中
2. THE Exchange_Engine SHALL 每个MicroTick执行一次订单撮合
3. WHEN 撮合订单时，THE Exchange_Engine SHALL 按照价格-时间优先原则匹配买卖订单
4. THE Exchange_Engine SHALL 计算并应用滑点效应基于订单簿深度
5. WHEN 订单成交时，THE Exchange_Engine SHALL 区分maker和taker并记录交易
6. THE Exchange_Engine SHALL 实时广播价格变动和成交信息给所有连接的客户端

### 需求 3: 公司经济模型

**用户故事:** 作为系统设计者，我希望公司具有确定性的经济模型，这样AI无法随意修改基础经济规则。

#### 验收标准

1. THE System SHALL 为每个公司维护以下属性：revenue(收入)、profit(利润)、growth_rate(增长率)、debt_ratio(负债率)、innovation(创新度)、sector(行业)、intrinsic_value(内在价值)、sentiment(情绪)
2. THE Economy_Engine SHALL 每个DayCycle根据公式更新公司内在价值：intrinsic_value += growth_rate * macro_growth - debt_ratio * interest_rate
3. THE System SHALL 禁止AI_Agent直接修改公司的核心经济属性
4. WHEN 公司发布财报时，THE Economy_Engine SHALL 基于revenue和profit计算实际业绩
5. THE Economy_Engine SHALL 每个WeekCycle更新行业增长率

### 需求 4: 股票价格计算

**用户故事:** 作为系统设计者，我希望股票价格由多因素驱动的确定性公式计算，这样价格变动是可预测和可解释的。

#### 验收标准

1. THE Exchange_Engine SHALL 每个MicroTick根据以下公式更新股票价格：price_change = order_imbalance * liquidity_factor + sentiment * 0.0005 + (intrinsic_value - price) * mean_reversion + macro_factor + noise
2. THE Exchange_Engine SHALL 应用价格变动：price *= (1 + price_change)
3. THE System SHALL 确保order_imbalance基于订单簿的买卖压力计算
4. THE System SHALL 确保mean_reversion因子使价格向内在价值回归
5. THE System SHALL 添加随机噪声以模拟市场微观结构噪音

### 需求 5: 宏观层AI代理

**用户故事:** 作为玩家，我希望系统模拟中央银行和政府行为，这样市场受到宏观政策影响。

#### 验收标准

1. THE System SHALL 每个MacroCycle调用CentralBankGPT生成货币政策决策
2. WHEN CentralBankGPT执行时，THE AI_Orchestrator SHALL 提供当前市场状态、通胀率、失业率作为输入
3. THE System SHALL 验证CentralBankGPT输出包含：interest_rate_change(利率变动，范围[-0.5, 0.5])、liquidity_injection(流动性注入)、policy_tone(政策基调)、risk_warning(风险警告)
4. THE System SHALL 每个MacroCycle调用GovernmentGPT生成财政政策
5. WHEN GovernmentGPT执行时，THE System SHALL 验证输出包含：tax_change(税收变化)、regulation_level(监管水平)、trade_tensions(贸易紧张度)、sanction_target(制裁目标)
6. THE Macro_Engine SHALL 应用宏观政策输出到经济模型中

### 需求 6: 机构AI代理(FundGPT)

**用户故事:** 作为玩家，我希望与AI控制的机构投资者竞争，这样市场具有动态对手。

#### 验收标准

1. THE System SHALL 为每个机构AI维护以下属性：id、capital(资本)、strategy_type(策略类型)、risk_tolerance(风险容忍度)、reaction_speed(反应速度)、belief_model(信念模型)、memory_vector(记忆向量)
2. THE System SHALL 每个TradeCycle批量调用最多50个FundGPT实例
3. WHEN FundGPT执行时，THE AI_Orchestrator SHALL 提供市场状态、公司数据、订单流、AI记忆、时间阶段作为输入
4. THE System SHALL 验证FundGPT输出为有效的交易动作数组
5. THE System SHALL 将FundGPT的交易意图转换为真实订单并提交到Exchange_Engine
6. THE System SHALL 每个WeekCycle更新机构AI的策略参数基于历史收益

### 需求 7: 信息层AI代理

**用户故事:** 作为玩家，我希望接收AI生成的新闻和社交媒体情绪，这样市场信息环境更真实。

#### 验收标准

1. THE System SHALL 每个MacroCycle调用NewsGPT生成市场新闻
2. WHEN NewsGPT执行时，THE System SHALL 验证输出包含：headline(标题)、sector(相关行业)、sentiment(情绪，范围[-30, 30])、volatility_impact(波动影响)、credibility(可信度)
3. THE System SHALL 每个MacroCycle调用SocialGPT生成社交情绪
4. WHEN SocialGPT执行时，THE System SHALL 验证输出包含：hype_level(炒作水平)、fear_level(恐慌水平)、sentiment_shift(情绪转变)、rumor_probability(谣言概率)
5. THE Event_Engine SHALL 将新闻和社交情绪应用到相关公司的sentiment属性

### 需求 8: 分析层AI代理

**用户故事:** 作为玩家，我希望获得AI生成的市场分析，这样我可以参考专业意见做决策。

#### 验收标准

1. THE System SHALL 每60秒调用MacroAnalystGPT生成市场分析
2. WHEN MacroAnalystGPT执行时，THE System SHALL 验证输出包含：market_phase(市场阶段)、crash_probability(崩盘概率)、bubble_score(泡沫指数)、sector_rotation(行业轮动建议)
3. THE System SHALL 将分析结果广播给所有玩家
4. THE System SHALL 存储历史分析数据用于AI记忆检索

### 需求 9: 公司行为AI(CEOGPT)

**用户故事:** 作为玩家，我希望公司管理层做出战略决策，这样公司不是静态实体。

#### 验收标准

1. THE System SHALL 每个DayCycle为每个公司调用CEOGPT
2. WHEN CEOGPT执行时，THE System SHALL 验证输出包含：buyback(回购股票数量)、issue_shares(增发股票数量)、product_announce(产品发布)
3. THE Economy_Engine SHALL 应用CEO决策到公司状态
4. WHEN 公司回购股票时，THE System SHALL 减少流通股数量并调整价格
5. WHEN 公司增发股票时，THE System SHALL 增加流通股数量并稀释现有股东

### 需求 10: AI调度器

**用户故事:** 作为系统设计者，我希望有统一的AI调度机制，这样所有AI调用是协调和高效的。

#### 验收标准

1. THE AI_Orchestrator SHALL 收集当前世界状态包括：market_state、macro_state、company_data、order_flow、ai_memory、time_phase
2. THE AI_Orchestrator SHALL 为每个AI类型构建标准化的Prompt输入结构
3. THE AI_Orchestrator SHALL 批量调用LLM以提高效率
4. WHEN AI返回输出时，THE AI_Orchestrator SHALL 验证JSON格式正确性
5. THE AI_Orchestrator SHALL 验证所有数值输出在允许范围内：sentiment ∈ [-30,30]、volatility ≤ 0.05、interest_change ≤ 0.5
6. IF AI输出无效，THEN THE AI_Orchestrator SHALL 使用默认值或重试
7. THE AI_Orchestrator SHALL 将验证后的AI输出转换为游戏参数

### 需求 11: 事件系统

**用户故事:** 作为玩家，我希望遇到随机市场事件，这样游戏更具挑战性和不可预测性。

#### 验收标准

1. THE Event_Engine SHALL 从以下来源生成事件：宏观AI、新闻AI、分析AI、随机黑天鹅事件
2. WHEN 事件触发时，THE Event_Engine SHALL 仅影响以下参数：sentiment、volatility、intrinsic_value、policy
3. THE Event_Engine SHALL 为每个事件分配影响强度和持续时间
4. THE System SHALL 广播重大事件给所有玩家
5. THE Event_Engine SHALL 记录所有历史事件用于AI记忆

### 需求 12: 玩家系统

**用户故事:** 作为玩家，我希望能够创建基金、发布研究、影响市场，这样我可以与AI互动。

#### 验收标准

1. WHEN 玩家创建基金时，THE System SHALL 分配一个FundGPT实例使用玩家定义的策略
2. WHEN 玩家发布研究报告时，THE System SHALL 将其作为输入提供给NewsGPT
3. WHEN 玩家在社交媒体发言时，THE System SHALL 将其作为输入提供给SocialGPT
4. WHEN 玩家创建公司时，THE System SHALL 分配一个CEOGPT实例
5. THE System SHALL 为每个玩家维护信誉评分
6. THE System SHALL 让AI评估玩家的历史表现并决定是否跟随或做空玩家

### 需求 13: AI记忆系统

**用户故事:** 作为系统设计者，我希望AI能够学习和进化，这样市场行为随时间变得更复杂。

#### 验收标准

1. THE System SHALL 为每个AI_Agent维护记忆包含：past_returns(过去收益)、successful_strategies(成功策略)、trusted_players(信任的玩家)、feared_sectors(恐惧的行业)
2. THE System SHALL 将AI记忆存储在向量数据库中
3. WHEN 构建AI Prompt时，THE AI_Orchestrator SHALL 从向量数据库检索最相关的历史记忆
4. THE System SHALL 每个WeekCycle更新AI记忆基于最新表现
5. THE System SHALL 使用嵌入模型将记忆转换为向量表示

### 需求 14: 市场稳定机制

**用户故事:** 作为玩家，我希望市场有保护机制，这样不会出现极端的系统性崩溃。

#### 验收标准

1. WHEN 股票价格单日变动超过20%时，THE System SHALL 触发熔断机制暂停交易5分钟游戏时间
2. THE System SHALL 运行自动做市商在流动性不足时提供买卖报价
3. THE System SHALL 限制单个玩家或AI的最大订单速率为每秒10笔
4. WHEN 订单簿深度低于阈值时，THE System SHALL 激活流动性保护机制
5. WHEN 泡沫指数超过80时，THE System SHALL 自动生成空头压力
6. THE System SHALL 记录所有稳定机制触发事件

### 需求 15: 房间和网关架构

**用户故事:** 作为玩家，我希望能够加入不同的游戏房间，这样可以与不同群体竞争。

#### 验收标准

1. THE Gateway SHALL 接收玩家连接并进行身份验证
2. WHEN 玩家请求加入房间时，THE Gateway SHALL 将玩家路由到指定的Room_Server
3. THE Room_Server SHALL 为每个房间维护独立的游戏状态
4. THE Room_Server SHALL 协调该房间的Exchange_Engine、Macro_Engine、AI_Orchestrator、Event_Engine、Economy_Engine
5. THE Room_Server SHALL 每个MicroTick广播市场数据给房间内的所有玩家
6. THE Gateway SHALL 处理跨房间消息路由

### 需求 16: 数据持久化

**用户故事:** 作为系统设计者，我希望有高效的数据存储方案，这样系统可以处理高频数据和历史查询。

#### 验收标准

1. THE System SHALL 使用Redis或内存数据库存储高频数据：当前价格、订单簿、实时行情
2. THE System SHALL 使用ClickHouse存储历史数据：历史价格、交易记录、财报数据
3. THE System SHALL 使用向量数据库存储AI记忆
4. THE System SHALL 每个MicroTick将价格数据写入内存缓存
5. THE System SHALL 每个DayCycle将聚合数据批量写入ClickHouse
6. THE System SHALL 每个WeekCycle备份AI记忆向量

### 需求 17: 完整运行循环

**用户故事:** 作为系统设计者，我希望系统按照明确的执行顺序运行，这样所有组件协调工作。

#### 验收标准

1. THE System SHALL 每0.5秒执行MicroTick：撮合订单、更新订单簿、更新价格、广播行情
2. THE System SHALL 每2秒执行TradeCycle：收集市场状态、构建机构Prompt、调用FundGPT、生成交易意图、转换订单、提交订单簿
3. THE System SHALL 每10秒执行MacroCycle：调用CentralBankGPT、调用GovernmentGPT、调用NewsGPT、调用SocialGPT、更新利率、更新宏观变量、更新情绪、更新行业波动
4. THE System SHALL 每60秒执行AnalysisCycle：调用MacroAnalystGPT、更新泡沫指数、更新崩盘概率、更新行业轮动
5. THE System SHALL 每240秒执行DayCycle：发布财报、分红、CEO行为、公司成长
6. THE System SHALL 每1200秒执行WeekCycle：行业成长变化、资金轮动、AI策略再训练
7. THE System SHALL 每7200秒执行MonthCycle：经济周期状态机转换(boom/bubble/crash/recovery)

### 需求 18: 经济周期状态机

**用户故事:** 作为玩家，我希望体验完整的经济周期，这样游戏具有长期战略深度。

#### 验收标准

1. THE Macro_Engine SHALL 维护经济周期状态：boom(繁荣)、bubble(泡沫)、crash(崩盘)、recovery(复苏)
2. THE Macro_Engine SHALL 每个MonthCycle评估是否转换经济周期状态
3. WHEN 处于boom状态时，THE System SHALL 提高growth_rate和降低volatility
4. WHEN 处于bubble状态时，THE System SHALL 提高sentiment和增加泡沫指数
5. WHEN 处于crash状态时，THE System SHALL 大幅降低价格和提高volatility
6. WHEN 处于recovery状态时，THE System SHALL 逐步恢复growth_rate和降低fear_level
7. THE System SHALL 广播经济周期状态变化给所有玩家

### 需求 19: 订单类型和执行

**用户故事:** 作为玩家，我希望支持多种订单类型，这样我可以实施复杂的交易策略。

#### 验收标准

1. THE Exchange_Engine SHALL 支持以下订单类型：市价单(market order)、限价单(limit order)、止损单(stop loss)、止盈单(take profit)
2. WHEN 玩家提交市价单时，THE Exchange_Engine SHALL 立即以最优价格成交
3. WHEN 玩家提交限价单时，THE Exchange_Engine SHALL 将订单添加到订单簿等待匹配
4. WHEN 价格触发止损条件时，THE Exchange_Engine SHALL 自动执行止损单
5. WHEN 价格触发止盈条件时，THE Exchange_Engine SHALL 自动执行止盈单
6. THE Exchange_Engine SHALL 为每个订单分配唯一ID并跟踪状态

### 需求 20: 玩家持仓和资产管理

**用户故事:** 作为玩家，我希望系统准确跟踪我的持仓和资产，这样我可以监控投资组合表现。

#### 验收标准

1. THE System SHALL 为每个玩家维护现金余额和股票持仓
2. WHEN 订单成交时，THE System SHALL 更新玩家的现金和持仓
3. THE System SHALL 实时计算玩家的投资组合总价值
4. THE System SHALL 计算玩家的未实现盈亏和已实现盈亏
5. THE System SHALL 每个DayCycle计算并发放股息到玩家现金账户
6. THE System SHALL 提供投资组合历史表现图表

### 需求 21: 配置解析和验证

**用户故事:** 作为系统管理员，我希望通过配置文件定义游戏参数，这样可以灵活调整游戏平衡。

#### 验收标准

1. THE System SHALL 从JSON配置文件加载游戏参数
2. WHEN 系统启动时，THE System SHALL 验证所有必需的配置参数存在
3. THE System SHALL 验证配置参数在有效范围内
4. IF 配置无效，THEN THE System SHALL 记录错误并使用默认值
5. THE System SHALL 支持热重载配置文件无需重启服务器

### 需求 22: 日志和监控

**用户故事:** 作为系统管理员，我希望有完善的日志和监控，这样可以诊断问题和优化性能。

#### 验收标准

1. THE System SHALL 记录所有AI调用的输入和输出
2. THE System SHALL 记录所有订单提交和成交
3. THE System SHALL 记录所有价格变动和原因
4. THE System SHALL 记录所有事件触发
5. THE System SHALL 提供实时性能指标：延迟、吞吐量、AI响应时间
6. THE System SHALL 提供告警机制当系统异常时

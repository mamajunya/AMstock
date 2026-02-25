# Python AI Services Implementation

## 已完成组件

### 1. 公司经济模型 (amstock_ai/models/company.py)
- Company 类：完整的公司经济状态
- FinancialHealth 枚举：6 个健康等级
- Modifier 系统：临时效果修改器
- 财务健康计算：基于债务比率、利润率、现金比率
- 破产进度系统：渐进式破产处理

### 2. 宏观经济模型 (amstock_ai/models/macro.py)
- MacroState 类：宏观经济状态
- EconomicCycle 枚举：4 个经济周期阶段
- Policy 系统：货币、财政、监管政策
- 利率调整机制
- 经济周期进度系统

### 3. 经济引擎 (amstock_ai/engines/economy_engine.py)
- 日循环操作：每日收入、支出、利息
- 周循环操作：收入变化、利润更新
- 破产处理：自动检测和处理
- 事件修改器应用
- 公司快照功能

### 4. 宏观引擎 (amstock_ai/engines/macro_engine.py)
- 宏观状态管理
- 政策应用和过期
- 经济周期进度
- 市场情绪更新
- 利率调整

### 5. 事件引擎 (amstock_ai/engines/event_engine.py)
- 随机事件生成
- 事件模板系统
- 事件修改器创建
- 事件历史查询

### 6. AI 调度器 (amstock_ai/ai/orchestrator.py)
- AIOrchestrator：LLM 调用管理
- AIRateController：速率限制和缓存
- 优先级队列
- 响应解析和验证
- 支持多种 AI 代理类型

### 7. FastAPI 服务 (amstock_ai/main.py)
- RESTful API 端点
- 健康检查
- 经济引擎端点
- 宏观引擎端点
- 事件引擎端点
- AI 请求端点

## 测试覆盖

### 单元测试
- test_company.py：公司模型测试（8 个测试）
- test_economy_engine.py：经济引擎测试（9 个测试）

测试覆盖：
- 公司创建和状态管理
- 财务健康计算
- 修改器应用和过期
- 破产进度
- 日/周循环操作
- 事件修改器应用
- 快照功能
- 行业查询

## API 端点

### 健康检查
- GET /health

### 经济引擎
- POST /economy/companies - 创建公司
- GET /economy/companies - 获取所有公司
- GET /economy/companies/{symbol} - 获取特定公司
- POST /economy/day-cycle - 运行日循环
- POST /economy/week-cycle - 运行周循环

### 宏观引擎
- GET /macro/state - 获取宏观状态
- POST /macro/tick - 运行宏观 tick
- POST /macro/cycle-tick - 运行周期 tick
- POST /macro/policies - 应用政策

### 事件引擎
- POST /events/generate - 生成事件
- GET /events/recent - 获取最近事件

### AI 服务
- POST /ai/request - 提交 AI 请求
- POST /ai/process-queue - 处理队列

## 依赖项

### 核心依赖
- fastapi: Web 框架
- uvicorn: ASGI 服务器
- pydantic: 数据验证
- langchain: LLM 集成
- langchain-openai: OpenAI 集成

### 数据库
- redis: 高频数据
- clickhouse-driver: 历史数据
- qdrant-client: 向量数据库

### 开发依赖
- pytest: 测试框架
- pytest-asyncio: 异步测试
- hypothesis: 属性测试
- black: 代码格式化
- ruff: 代码检查

## 使用方法

### 安装
```bash
cd python-services
poetry install
```

### 配置
复制 `.env.example` 到 `.env` 并配置：
```
OPENAI_API_KEY=your_key
REDIS_URL=redis://localhost:6379
CLICKHOUSE_HOST=localhost
QDRANT_URL=http://localhost:6333
```

### 运行测试
```bash
poetry run pytest
```

### 启动服务
```bash
poetry run uvicorn amstock_ai.main:app --reload
```

服务将在 http://localhost:8000 启动

### API 文档
访问 http://localhost:8000/docs 查看交互式 API 文档

## 代码统计

- Python 代码：~1500 行
- 测试代码：~400 行
- 总计：~1900 行

## 特性

1. **完整的经济模拟**
   - 公司财务状态
   - 宏观经济周期
   - 政策影响

2. **事件系统**
   - 随机事件生成
   - 临时修改器
   - 自动过期

3. **AI 集成**
   - LLM 调用管理
   - 速率限制
   - 响应缓存
   - 优先级队列

4. **RESTful API**
   - 完整的 CRUD 操作
   - 异步支持
   - 自动文档生成

## 下一步

Python AI 系统已完成基础实现。可以：
1. 添加更多 AI 代理类型
2. 实现向量数据库记忆系统
3. 添加更多事件模板
4. 集成到完整系统中

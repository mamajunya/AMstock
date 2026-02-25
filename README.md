# AMstock - AI 驱动的股票交易模拟游戏

AMstock 是一个多人在线股票交易模拟游戏，通过 AI 驱动的市场事件、公司行为和宏观经济变化，模拟真实股票市场的复杂动态。

## 快速开始

### 前置要求
- Docker 20.10+ & Docker Compose 2.0+
- AI API Key（火山引擎 / OpenAI 兼容接口）

### 部署

```bash
# 1. 配置环境变量
cp .env.example .env
# 编辑 .env，填入 API Key 和参数

# 2. 启动所有服务
docker-compose up -d --build

# 3. 访问
# 客户端: http://localhost:3000
# Gateway API: http://localhost:8080
```

### 停止

```bash
docker-compose down
```

## 核心功能

- 实时股票交易（买入/卖出/限价单）
- AI 驱动的市场事件：央行决策、政府政策、CEO 决策、新闻事件
- 动态公司系统：IPO 上市、收购、控股、破产
- K 线图 + 折线图，支持历史数据懒加载
- 多语言支持（中文/英文）
- 自定义服务器连接（支持远程部署后通过 IP 连接）
- 玩家注册/登录系统，投资组合管理

## 技术架构

```
客户端 (React + Nginx, :3000)
    ↓ WebSocket / HTTP (nginx 反向代理)
Gateway (Go, :8080)
    ↓
市场模拟器 ←→ AI Service (Python, :8000)
    ↓
Exchange Engine (Rust, :50051)
    ↓
Redis / ClickHouse / Qdrant
```

### 服务组成

| 服务 | 语言 | 端口 | 说明 |
|------|------|------|------|
| client | React/TS | 3000 | Web 客户端 + Nginx 反向代理 |
| gateway | Go | 8080 | WebSocket、认证、市场模拟 |
| ai-service | Python | 8000 | AI 代理（LLM 调用） |
| exchange-engine | Rust | 50051 | 订单撮合引擎 |
| clearing-engine | Rust | 50052 | 清算引擎 |
| event-sequencer | Rust | 50053 | 事件序列器 |
| room-server | Go | 8081 | 房间管理 |
| redis | - | 6379 | 高频数据缓存 |
| clickhouse | - | 8123 | 历史数据存储 |
| qdrant | - | 6333 | AI 向量记忆 |

## 项目结构

```
AMstock/
├── client/                 # React 客户端
├── go-services/            # Go 服务（Gateway + Room）
├── python-services/        # Python AI 服务
├── exchange-engine/        # Rust 交易引擎
├── clearing-engine/        # Rust 清算引擎
├── event-sequencer/        # Rust 事件序列器
├── data/                   # 持久化数据（玩家、认证）
├── docker-compose.yml      # 服务编排
├── .env                    # 环境配置
└── clear-database.ps1      # 数据库清理脚本
```

## 环境配置 (.env)

关键配置项：

```env
# AI 接口
OPENAI_API_KEY=你的API密钥
OPENAI_API_BASE=https://XXXX
OPENAI_MODEL=你的模型端点

# 翻译接口（SiliconFlow 示例）
TRANSLATION_API_KEY=你的翻译API密钥
TRANSLATION_API_BASE=https://api.siliconflow.cn/v1
TRANSLATION_MODEL=Qwen/Qwen2.5-7B-Instruct

# 游戏时间（1.0 = 实时，360 = 10秒=1小时）
GAME_TIME_SCALE=1.0

# 市场参数
MARKET_MICRO_TICK_MS=500      # 微观价格更新间隔
MARKET_TRADE_TICK_MS=2000     # 交易撮合间隔
MARKET_MACRO_TICK_MS=10000    # 宏观事件间隔
MARKET_DAY_TICK_MS=120000     # 日周期（2分钟）

# 初始资金
INITIAL_CASH=100000
```

## 远程访问

部署后，远程用户通过 `http://服务器IP:3000` 访问。客户端内置服务器选择页面：
- 点击"当前服务器"即可自动通过 nginx 反向代理连接
- 也可输入自定义 IP:端口 直连 Gateway

## 常用命令

```powershell
# 启动所有服务
docker-compose up -d --build

# 只重建客户端
docker-compose up -d --build client

# 只重建后端
docker-compose up -d --build gateway ai-service

# 查看日志
docker-compose logs -f gateway
docker-compose logs -f ai-service

# 清理数据库
.\clear-database.ps1

# 停止所有服务
docker-compose down
```

## 许可证

MIT

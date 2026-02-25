# AMstock - AI 驱动的股票交易模拟游戏

AMstock 是一个多人在线股票交易模拟游戏，通过 AI 驱动的市场事件、公司行为和宏观经济变化，模拟真实股票市场的复杂动态。

## 快速开始

### 前置要求
- Docker 20.10+ & Docker Compose 2.0+
- AI API Key(OpenAI 兼容接口)

### 部署

```bash
# 1. 配置环境变量
cp .env.example .env
# 编辑 .env，填入 API Key 和参数

# 2. 启动所有服务
# Linux / macOS
chmod +x start.sh stop.sh
./start.sh

# Windows (PowerShell)
.\start.ps1

# 或直接使用 docker-compose
docker-compose up -d --build

# 3. 访问
# 客户端: http://localhost:3000
# Gateway API: http://localhost:8080
```

### 停止

```bash
# Linux / macOS
./stop.sh

# Windows (PowerShell)
.\stop.ps1

# 或直接
docker-compose down
```

## 核心功能

- 实时股票交易（买入/卖出/限价单）
- AI 驱动的市场事件：央行决策、政府政策、CEO 决策、新闻事件
- 动态公司系统：IPO 上市、收购、控股、破产
- K 线图 + 折线图，支持历史数据懒加载
- 宏观经济周期（繁荣 → 泡沫 → 崩盘 → 复苏）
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
| gateway | Go | 8080 | WebSocket、认证、市场模拟、做市商、风控 |
| ai-service | Python | 8000 | AI 代理（LLM 调用）、宏观/经济/事件引擎 |
| exchange-engine | Rust | 50051 | 订单撮合引擎（gRPC） |
| clearing-engine | Rust | 50052 | 清算引擎 |
| event-sequencer | Rust | 50053 | 事件序列器 |
| room-server | Go | 8081 | 房间管理 |
| redis | - | 6379 | 高频数据缓存 |
| clickhouse | - | 8123 | 历史数据存储（K线、交易记录） |
| qdrant | - | 6333 | AI 向量记忆 |

## 项目结构

```
AMstock/
├── client/                 # React 客户端
│   ├── src/components/     # UI 组件（交易面板、K线、订单簿等）
│   ├── src/store/          # Zustand 状态管理
│   ├── electron/           # Electron 桌面端配置
│   └── Dockerfile
├── go-services/            # Go 服务（Gateway + Room）
│   └── internal/           # gateway, room, market, auth, risk, marketmaker...
├── python-services/        # Python AI 服务
│   └── amstock_ai/         # agents, engines, models, memory
├── exchange-engine/        # Rust 交易引擎
├── clearing-engine/        # Rust 清算引擎
├── event-sequencer/        # Rust 事件序列器
├── data/                   # 持久化数据（玩家、认证）
├── tests/                  # 集成测试
├── docker-compose.yml      # 服务编排
├── .env                    # 环境配置
├── start.sh / start.ps1    # 启动脚本（Linux / Windows）
├── stop.sh / stop.ps1      # 停止脚本（Linux / Windows）
├── deploy.sh / deploy.ps1  # 部署脚本
└── clear-database.ps1      # 数据库清理脚本
```

## 环境配置 (.env)

关键配置项：

```env
# AI 接口（OpenAI 兼容）
OPENAI_API_KEY=你的API密钥
OPENAI_API_BASE=https://XXXX
OPENAI_MODEL=你的模型端点

# 翻译接口（可独立配置不同服务商）
TRANSLATION_API_KEY=你的翻译API密钥
TRANSLATION_API_BASE=https://api.siliconflow.cn/v1
TRANSLATION_MODEL=Qwen/Qwen2.5-7B-Instruct

# 游戏时间倍率（1.0 = 实时，360 = 10秒=1小时）
GAME_TIME_SCALE=1.0

# 市场参数
MARKET_MICRO_TICK_MS=500      # 微观价格更新间隔
MARKET_TRADE_TICK_MS=3000     # 交易撮合间隔
MARKET_MACRO_TICK_MS=10000    # 宏观事件间隔
MARKET_DAY_TICK_MS=120000     # 日周期
MARKET_BASE_VOLATILITY=0.03   # 基础波动率
MARKET_PRICE_CHANGE_LIMIT=0.04
MARKET_SENTIMENT_STRENGTH=0.002

# 初始资金
INITIAL_CASH=100000
```

### 市场配置方案

| 方案 | MicroTick | TradeTick | MacroTick | DayTick | 波动率 | 适用场景 |
|------|-----------|-----------|-----------|---------|--------|----------|
| 慢速 | 2000ms | 10000ms | 30000ms | 600000ms | 1% | 新手 |
| 标准 | 500ms | 2000ms | 10000ms | 240000ms | 2% | 常规 |
| 动态 | 500ms | 3000ms | 10000ms | 120000ms | 3% | 推荐 |
| 快速 | 100ms | 500ms | 5000ms | 120000ms | 3% | 高频 |

## SMTP 邮箱配置（验证码登录）

系统使用邮箱验证码进行玩家登录认证。配置链路：`.env` → `docker-compose.yml` (gateway 环境变量) → `go-services/internal/auth/auth.go`

```env
# SMTP 服务器
SMTP_HOST=smtp.exmail.qq.com
SMTP_PORT=465
SMTP_USER=your@email.com
SMTP_PASSWORD=your_smtp_password
SMTP_FROM=your@email.com
```

常见邮箱 SMTP 配置：

| 邮箱 | SMTP 地址 | 端口 | 备注 |
|------|-----------|------|------|
| QQ 企业邮箱 | smtp.exmail.qq.com | 465 | 使用邮箱密码 |
| QQ 邮箱 | smtp.qq.com | 465 | 需开启 SMTP 并使用授权码 |
| 163 邮箱 | smtp.163.com | 465 | 需开启 SMTP 并使用授权码 |
| Gmail | smtp.gmail.com | 587 | 需使用应用专用密码 |

## 远程访问

部署后，远程用户通过 `http://服务器IP:3000` 访问。客户端内置服务器选择页面：
- 点击"当前服务器"即可自动通过 nginx 反向代理连接
- 也可输入自定义 IP:端口 直连 Gateway

只需开放 3000 端口，所有 API 和 WebSocket 流量通过 nginx 反向代理到 Gateway。

## 常用命令

```bash
# ===== 启动/停止 =====
./start.sh                              # Linux 启动
./stop.sh                               # Linux 停止
.\start.ps1                             # Windows 启动
.\stop.ps1                              # Windows 停止

# ===== Docker Compose =====
docker-compose up -d --build             # 构建并启动全部
docker-compose up -d --build client      # 只重建客户端
docker-compose up -d --build gateway ai-service  # 只重建后端
docker-compose ps                        # 查看服务状态
docker-compose logs -f gateway           # 查看 Gateway 日志
docker-compose logs -f ai-service        # 查看 AI 服务日志
docker-compose down                      # 停止
docker-compose down -v                   # 停止并删除数据
```

## 本地开发

如需本地开发而非 Docker 部署，需要：
- Rust 1.83+ (+ protoc 编译器)
- Go 1.21+
- Python 3.11+
- Node.js 18+

## 已知问题

- ClickHouse 端口 9000 可能与 Windows Hyper-V 冲突，docker-compose.yml 中已移除该端口映射
- 中国网络环境下 Go 服务已配置 `GOPROXY=https://goproxy.cn,direct`

## 问题反馈:
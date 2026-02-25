# AMstock 部署指南

## Docker Compose 部署（推荐）

### 1. 配置环境

```bash
cp .env.example .env
# 编辑 .env，填入 AI API Key 和 SMTP 配置
```

### 2. 启动

```bash
docker-compose up -d --build
```

首次构建需要下载镜像和编译，约 5-10 分钟。

### 3. 访问

- 客户端: http://localhost:3000
- Gateway API: http://localhost:8080
- AI Service: http://localhost:8000/docs

### 4. 远程访问

确保服务器防火墙开放 3000 端口。远程用户访问 `http://服务器IP:3000`，在服务器选择页面点击"当前服务器"即可。

所有 API 和 WebSocket 流量通过 nginx (:3000) 反向代理到 Gateway (:8080)，无需额外暴露端口。

## 常用操作

```bash
# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f gateway
docker-compose logs -f ai-service

# 重建单个服务
docker-compose up -d --build client
docker-compose up -d --build gateway ai-service

# 清理数据库（Windows）
.\clear-database.ps1

# 停止所有服务
docker-compose down

# 停止并删除所有数据
docker-compose down -v
```

## 中国网络环境

Go 服务的 Dockerfile 中已配置 `GOPROXY=https://goproxy.cn,direct`。

## 已知问题

- ClickHouse 端口 9000 可能与 Windows Hyper-V 冲突，docker-compose.yml 中已移除该端口映射
- 如需本地开发，需要 Rust 1.83+、Go 1.21+、Python 3.11+、Node.js 18+

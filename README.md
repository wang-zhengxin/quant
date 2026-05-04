# QuantSaaS 量化交易系统

中文 | [English](#english)

QuantSaaS 是一个面向量化交易投资者的智能量化管理系统。当前仓库包含 Go SaaS 后端 Stage 3、simulated LocalAgent 和 React Web 前端，目标是通过 SaaS 控制面、策略实例管理、参数优化实验室、回测分析和本地执行端架构，逐步构建完整的量化交易平台。

> 当前后端 Stage 3 已跑通认证、实例管理、Dashboard、参数优化占位接口、回测占位接口、纯策略 `Step()` 内核、SaaS 侧 Cron Tick、Agent WebSocket Hub 和 simulated LocalAgent；真实 GA、真实回测和真实交易所执行将在后续阶段补齐。

## 技术栈

### 后端

- Go
- Gin
- GORM Code-First + PostgreSQL
- Redis
- JWT
- Zap
- AutoMigrate，不使用 SQL migration 文件

### 前端

- React 18
- TypeScript
- Vite
- Tailwind CSS v4
- React Router v6
- TanStack Query
- Zustand
- Recharts

## 架构原则

- SaaS 后端不保存交易所 API Key。
- API Key 只允许存在于用户本地的 `config.agent.yaml`。
- PostgreSQL 是唯一主数据库。
- Redis 只做缓存，不做信号传递通道。
- 策略 `Step()` 必须保持纯函数，禁止网络、数据库、文件 I/O。
- GORM struct 是数据库 schema 真源，使用 AutoMigrate。

## 当前目录结构

```text
.
├── cmd/
│   ├── saas/                  # SaaS 后端入口
│   └── agent/                 # 本地执行端入口
├── internal/
│   ├── agent/                 # LocalAgent 配置、WS 客户端、模拟交易所
│   ├── protocol/              # SaaS 与 LocalAgent 共享 WebSocket 协议
│   ├── quant/
│   │   ├── market/            # KLine 降级为策略输入
│   │   └── strategy/          # 纯策略 Step() 内核
│   └── saas/
│       ├── api/               # Gin 路由、DTO、handlers、中间件
│       ├── auth/              # JWT 和密码哈希
│       ├── cache/             # Redis wrapper
│       ├── config/            # YAML/env 配置加载
│       ├── engine/            # Cron scheduler 和实例 tick 编排
│       ├── logging/           # Zap logger
│       ├── store/             # GORM models、AutoMigrate、seed
│       └── ws/                # Agent WebSocket Hub
├── config.example.yaml        # 后端配置模板
├── config.agent.example.yaml  # 本地执行端配置模板
├── go.mod
├── go.sum
├── 交易系统文档/              # 系统设计与分阶段实现文档
└── .worktrees/quant-web-frontend/web-frontend/
    └── src/                   # React 前端源码
```

## 环境要求

- Go 1.25+
- Node.js + npm
- PostgreSQL 15+
- Redis 7+

## 创建 PostgreSQL 用户和数据库

使用具有创建用户和数据库权限的 PostgreSQL 管理员执行：

```sql
CREATE USER quantsaas WITH PASSWORD 'quantsaas';

CREATE DATABASE quantsaas
  OWNER quantsaas
  ENCODING 'UTF8';

GRANT ALL PRIVILEGES ON DATABASE quantsaas TO quantsaas;
```

如果用户可能已经存在，可以先执行：

```sql
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT FROM pg_catalog.pg_roles WHERE rolname = 'quantsaas'
  ) THEN
    CREATE USER quantsaas WITH PASSWORD 'quantsaas';
  ELSE
    ALTER USER quantsaas WITH PASSWORD 'quantsaas';
  END IF;
END
$$;
```

然后确认数据库不存在后再单独执行 `CREATE DATABASE`，因为 `CREATE DATABASE` 不能放在事务块中。

## 后端启动

复制配置文件：

```bash
cd "/Users/lewis/AI/量化交易"
cp config.example.yaml config.yaml
```

检查 `config.yaml`：

```yaml
app_role: dev
server:
  host: 127.0.0.1
  port: 8080
database:
  dsn: "host=127.0.0.1 user=quantsaas password=quantsaas dbname=quantsaas port=5432 sslmode=disable TimeZone=Asia/Shanghai"
redis:
  addr: 127.0.0.1:6379
  password: ""
  db: 0
jwt:
  issuer: quantsaas
  secret: "replace-with-env-secret"
  expires_hours: 168
engine:
  enabled: true
  cron_spec: "*/1 * * * *"
  bar_interval_seconds: 60
  seed_bars: true
```

启动 SaaS 后端：

```bash
go run ./cmd/saas -config config.yaml
```

默认地址：

```text
http://127.0.0.1:8080
```

健康冒烟检查：

```bash
curl -s http://127.0.0.1:8080/api/v1/system/status
```

注册用户：

```bash
curl -s -X POST http://127.0.0.1:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@quantsaas.local","password":"demo-password"}'
```

## LocalAgent 启动

先确认 SaaS 后端已启动，并且 `config.agent.yaml` 中的邮箱密码对应已注册用户。

```bash
cd "/Users/lewis/AI/量化交易"
cp config.agent.example.yaml config.agent.yaml
```

启动 simulated LocalAgent：

```bash
go run ./cmd/agent -config config.agent.yaml
```

`config.agent.yaml` 只保存在本机，已被 `.gitignore` 忽略。当前 LocalAgent 使用内存模拟交易所，仅用于验证 WebSocket、command_ack、delta_report 和 SaaS 状态收敛闭环。

## 前端启动

前端当前位于 worktree：

```bash
cd "/Users/lewis/AI/量化交易/.worktrees/quant-web-frontend/web-frontend"
npm install
npm run dev -- --host 127.0.0.1
```

默认地址：

```text
http://127.0.0.1:5173
```

如果只想看页面、不连接后端，可以启用 mock：

```bash
VITE_USE_MOCKS=true npm run dev -- --host 127.0.0.1
```

如果要让 Vite 前端连接真实后端，需要把 `/api` 代理到 `http://127.0.0.1:8080`。

## 当前后端 API

### Auth

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me`

### System

- `GET /api/v1/system/status`
- `GET /ws/agent`

### Instances

- `GET /api/v1/instances`
- `POST /api/v1/instances`
- `POST /api/v1/instances/:id/start`
- `POST /api/v1/instances/:id/stop`
- `DELETE /api/v1/instances/:id`

### Dashboard

- `GET /api/v1/dashboard/equity-snapshots?instance_id=<id>&range=7d|30d|90d`

### Evolution Compatibility

- `GET /api/v1/evolution/tasks`
- `POST /api/v1/evolution/tasks`
- `GET /api/v1/evolution/genomes`
- `POST /api/v1/evolution/tasks/:id/promote`

### Backtests Compatibility

- `POST /api/v1/backtests`
- `GET /api/v1/backtests/:id`

## 验证命令

```bash
cd "/Users/lewis/AI/量化交易"
gofmt -w cmd internal
go test ./...
go build -o /tmp/quantsaas-saas ./cmd/saas
go build -o /tmp/quantsaas-agent ./cmd/agent
rm /tmp/quantsaas-saas /tmp/quantsaas-agent
find . -name "*.sql"
```

期望：

- 测试全部通过。
- SaaS 后端和 LocalAgent 都可以构建。
- `find . -name "*.sql"` 没有输出。

## 开发阶段说明

### 已完成

- Stage 1：前端兼容 SaaS API MVP。
- Stage 2：纯策略内核和 Cron Tick。
- Stage 3：WebSocket Hub 和 simulated LocalAgent。

### 下一阶段

- Stage 4：真实 GA 进化与真实回测。

---

# English

[中文](#quantsaas-量化交易系统) | English

QuantSaaS is an intelligent quantitative trading management system for trading investors. This repository currently contains the Stage 3 Go SaaS backend, a simulated LocalAgent, and a React web frontend. The long-term goal is to build a complete quant trading platform with a SaaS control plane, strategy instance management, parameter optimization lab, backtesting, and a local execution agent architecture.

> The current backend Stage 3 supports authentication, instance management, dashboard snapshots, optimization placeholders, backtest placeholders, the pure strategy `Step()` engine, SaaS-side cron ticks, the Agent WebSocket Hub, and a simulated LocalAgent. Real GA, real backtesting, and real exchange execution will be implemented in later stages.

## Tech Stack

### Backend

- Go
- Gin
- GORM Code-First + PostgreSQL
- Redis
- JWT
- Zap
- AutoMigrate, with no SQL migration files

### Frontend

- React 18
- TypeScript
- Vite
- Tailwind CSS v4
- React Router v6
- TanStack Query
- Zustand
- Recharts

## Architecture Principles

- The SaaS backend never stores exchange API keys.
- API keys may only exist in the user's local `config.agent.yaml`.
- PostgreSQL is the only primary database.
- Redis is used only as a cache, not as a signal bus.
- Strategy `Step()` must remain a pure function with no network, database, or file I/O.
- GORM structs are the source of truth for the database schema, synchronized via AutoMigrate.

## Current Directory Structure

```text
.
├── cmd/
│   ├── saas/                  # SaaS backend entrypoint
│   └── agent/                 # Local execution agent entrypoint
├── internal/
│   ├── agent/                 # LocalAgent config, WS client, simulated exchange
│   ├── protocol/              # Shared WebSocket protocol
│   ├── quant/
│   │   ├── market/            # Downgrades KLine data into strategy inputs
│   │   └── strategy/          # Pure strategy Step() engine
│   └── saas/
│       ├── api/               # Gin routes, DTOs, handlers, middleware
│       ├── auth/              # JWT and password hashing
│       ├── cache/             # Redis wrapper
│       ├── config/            # YAML/env config loader
│       ├── engine/            # Cron scheduler and instance tick orchestration
│       ├── logging/           # Zap logger
│       ├── store/             # GORM models, AutoMigrate, seed data
│       └── ws/                # Agent WebSocket Hub
├── config.example.yaml        # Backend config template
├── config.agent.example.yaml  # LocalAgent config template
├── go.mod
├── go.sum
├── 交易系统文档/              # System design and phased implementation docs
└── .worktrees/quant-web-frontend/web-frontend/
    └── src/                   # React frontend source
```

## Requirements

- Go 1.25+
- Node.js + npm
- PostgreSQL 15+
- Redis 7+

## Create PostgreSQL User and Database

Run the following SQL as a PostgreSQL administrator:

```sql
CREATE USER quantsaas WITH PASSWORD 'quantsaas';

CREATE DATABASE quantsaas
  OWNER quantsaas
  ENCODING 'UTF8';

GRANT ALL PRIVILEGES ON DATABASE quantsaas TO quantsaas;
```

If the user may already exist, run this first:

```sql
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT FROM pg_catalog.pg_roles WHERE rolname = 'quantsaas'
  ) THEN
    CREATE USER quantsaas WITH PASSWORD 'quantsaas';
  ELSE
    ALTER USER quantsaas WITH PASSWORD 'quantsaas';
  END IF;
END
$$;
```

Then create the database separately after confirming it does not exist, because `CREATE DATABASE` cannot run inside a transaction block.

## Start the Backend

Copy the config file:

```bash
cd "/Users/lewis/AI/量化交易"
cp config.example.yaml config.yaml
```

Check `config.yaml`:

```yaml
app_role: dev
server:
  host: 127.0.0.1
  port: 8080
database:
  dsn: "host=127.0.0.1 user=quantsaas password=quantsaas dbname=quantsaas port=5432 sslmode=disable TimeZone=Asia/Shanghai"
redis:
  addr: 127.0.0.1:6379
  password: ""
  db: 0
jwt:
  issuer: quantsaas
  secret: "replace-with-env-secret"
  expires_hours: 168
engine:
  enabled: true
  cron_spec: "*/1 * * * *"
  bar_interval_seconds: 60
  seed_bars: true
```

Start the SaaS backend:

```bash
go run ./cmd/saas -config config.yaml
```

Default address:

```text
http://127.0.0.1:8080
```

Smoke check:

```bash
curl -s http://127.0.0.1:8080/api/v1/system/status
```

Register a user:

```bash
curl -s -X POST http://127.0.0.1:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@quantsaas.local","password":"demo-password"}'
```

## Start the LocalAgent

Make sure the SaaS backend is running and the email/password in `config.agent.yaml` belong to a registered user.

```bash
cd "/Users/lewis/AI/量化交易"
cp config.agent.example.yaml config.agent.yaml
```

Start the simulated LocalAgent:

```bash
go run ./cmd/agent -config config.agent.yaml
```

`config.agent.yaml` stays local and is ignored by `.gitignore`. The current LocalAgent uses an in-memory simulated exchange to verify the WebSocket, command_ack, delta_report, and SaaS state convergence loop.

## Start the Frontend

The frontend currently lives in a worktree:

```bash
cd "/Users/lewis/AI/量化交易/.worktrees/quant-web-frontend/web-frontend"
npm install
npm run dev -- --host 127.0.0.1
```

Default address:

```text
http://127.0.0.1:5173
```

To preview the UI without connecting to the backend, enable mocks:

```bash
VITE_USE_MOCKS=true npm run dev -- --host 127.0.0.1
```

To connect the Vite frontend to the real backend, proxy `/api` to `http://127.0.0.1:8080`.

## Current Backend API

### Auth

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me`

### System

- `GET /api/v1/system/status`
- `GET /ws/agent`

### Instances

- `GET /api/v1/instances`
- `POST /api/v1/instances`
- `POST /api/v1/instances/:id/start`
- `POST /api/v1/instances/:id/stop`
- `DELETE /api/v1/instances/:id`

### Dashboard

- `GET /api/v1/dashboard/equity-snapshots?instance_id=<id>&range=7d|30d|90d`

### Evolution Compatibility

- `GET /api/v1/evolution/tasks`
- `POST /api/v1/evolution/tasks`
- `GET /api/v1/evolution/genomes`
- `POST /api/v1/evolution/tasks/:id/promote`

### Backtests Compatibility

- `POST /api/v1/backtests`
- `GET /api/v1/backtests/:id`

## Verification Commands

```bash
cd "/Users/lewis/AI/量化交易"
gofmt -w cmd internal
go test ./...
go build -o /tmp/quantsaas-saas ./cmd/saas
go build -o /tmp/quantsaas-agent ./cmd/agent
rm /tmp/quantsaas-saas /tmp/quantsaas-agent
find . -name "*.sql"
```

Expected results:

- All tests pass.
- Both the SaaS backend and LocalAgent build successfully.
- `find . -name "*.sql"` prints no output.

## Development Stages

### Completed

- Stage 1: frontend-compatible SaaS API MVP.
- Stage 2: pure strategy engine and cron ticks.
- Stage 3: WebSocket Hub and simulated LocalAgent.

### Next

- Stage 4: real GA evolution and real backtesting.

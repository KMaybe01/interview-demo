# Interview Demo — Backend

Go 1.27 + Gin 1.12 后端服务，为前端 15 个技术演示场景及 AI Demo 提供 API 支持。无外部数据库，所有数据存储在内存中。

## 技术栈

| 组件 | 用途 |
|------|------|
| Go 1.27（`go.mod` 声明 `go 1.27.2`） | 语言 / 运行时 |
| Gin 1.12 | HTTP Web 框架 |
| golang-jwt v5 | JWT 双 Token（登录、刷新轮换、原子重放检测） |
| Gorilla WebSocket v1.5 | WebSocket 告警推送 |
| go-openai | LLM 聊天对接 (OpenAI 兼容 API) |
| swaggo/gin-swagger | Swagger API 文档（仅非 release 或显式开启） |

## 项目结构

```
apps/backend/
├── cmd/server/main.go       # 入口 :${PORT}，默认鉴权 + 优雅关闭 + 条件 Swagger
├── docs/                    # Swagger 自动生成的 API 文档
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── a2a/                 # A2A v1.0（Agent 卡片 / message/send / 任务状态机 / 取消 / well-known）
│   ├── agent/               # 智能体引擎（ReAct / Function Calling / Multi-Agent）
│   ├── airouter/            # AI 编排层（RAG → 工具 → 重试 → HITL 工单 → SSE 事件 + /api/ai/* handler）
│   ├── alert/               # 多协议告警（WebSocket / SSE / HTTP Polling 统一分发）
│   ├── auth/                # JWT 双 Token 认证（登录/刷新/原子重放检测 + Session Nonce）
│   ├── chat/                # LLM 对话（流式 / 模型管理 / 对话历史 / OpenAI/DeepSeek/Ollama）
│   ├── encryptedlog/        # 加密日志流（RSA 密钥交换 + AES-256-GCM 加密）
│   ├── gis/                 # GIS 随机点位生成（流式 JSON，单次上限 20 万点）
│   ├── guard/               # Prompt 注入检测 + PII 脱敏 + 输入分隔符隔离（唯一规则源）
│   ├── health/              # 健康检查端点
│   ├── knowledge/           # RAG 知识库（文档加载 / 一次分块 / 嵌入 / topK 向量检索）
│   ├── llm/                 # LLM Provider 注册表（OpenAI/DeepSeek/Gemini/Qwen/Ollama）+ 降级 + 熔断 + 定价
│   ├── lrucache/            # LRU 缓存演示（服务列表 / 配置 / 日志）
│   ├── mcp/                 # MCP 2026-07-28 无状态单端点（tools/call + MRTR + 幂等 + 双版本兼容）
│   ├── memory/              # 对话记忆管理（200 条滑窗 + 24h TTL）
│   ├── middleware/          # CORS / PromptGuard / ResponseCache
│   ├── model/               # 领域类型（按 domain 拆分 7 个文件）
│   ├── obs/                 # 可观测（链路追踪 / 运行计数 / 工具审计 / 离线评测 / Prompt 版本）
│   ├── payment/             # 支付状态机 + 幂等性 + CAS 并发控制 + 重试 + 安全校验
│   ├── rbac/                # RBAC 位运算权限校验
│   ├── requestload/         # 模拟请求延迟 / 失败
│   ├── schema/              # 动态 JSON Schema 表单定义 + 递归校验（正则预编译）
│   ├── sse/                 # SSE 日志流
│   ├── tool/                # 工具注册中心（白名单净化 + L0/L1/L2 权限 + 审批工单 + 超时 + 审计）
│   ├── upload/              # 大文件分片上传（SHA-256 校验 + 会话防抖持久化 + 路径边界校验）
│   └── vitals/              # Web Vitals 采集与聚合（CLS/FCP/INP/LCP/TTFB）
├── uploads/
│   └── sessions.json        # 上传会话持久化（临时文件原子替换）
├── go.mod / go.sum
├── .gitignore
└── README.md
```

## 快速启动

```bash
# 先在 apps/backend/.env 写入本地环境变量（已在 .gitignore 忽略）：
# JWT_SECRET=replace-with-a-long-random-secret
# AUTH_PASSWORD=admin123
# CORS_ORIGIN=http://localhost:5173
cd apps/backend
go run ./cmd/server/
```

服务启动时自动读取 `apps/backend/.env`（其次仓库根目录 `.env`）；未设置时 JWT 密钥与管理员口令会随机生成并打印在启动日志。

服务默认监听 `$PORT`（默认 8080）。前端开发服务器通过 Vite 代理 `/api` 请求到后端。除登录/刷新/验签/健康检查外，所有 `/api` 端点均要求 `Authorization: Bearer <token>`；浏览器原生 `EventSource` 无法设置请求头，SSE 场景需改用带 Authorization 的 fetch 流式读取。

## Swagger API 文档

非 release 模式或 `ENABLE_SWAGGER=true` 时，启动后访问 http://localhost:8080/swagger/index.html。生产默认不注册 Swagger 路由。

```bash
# 重新生成文档
swag init -g cmd/server/main.go -o docs
```

## 测试

```bash
cd apps/backend
go test ./... -v
go vet ./...
```

当前覆盖 26 个内部包，共 72 个非测试源文件 + 37 个测试文件 / 296 个 `Test*` 用例。核心编排层 `airouter` 已补齐护栏、HITL 与 Chat 分支测试；`middleware`、`model` 仍无独立测试文件。

## API 路由

### 公开端点（无需认证，白名单）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/auth/login` | 用户名密码登录，返回 Access + Refresh Token |
| POST | `/api/auth/refresh` | 轮换 Refresh Token，原子重放检测 |
| GET | `/api/auth/check` | 校验 Access Token 有效性 |
| GET | `/api/health` | 健康检查 |
| GET | `/healthz` | K8s 存活探针 |
| GET | `/.well-known/agent.json` | A2A Agent Card（域级约定，不在 `/api` 下） |
| GET | `/swagger/*any` | 仅非 release 或 `ENABLE_SWAGGER=true` 时注册 |

### 受保护端点（均需 Bearer Token）

其余 `/api/*` 一律要求 JWT，包括：

| 分组 | 路径示例 |
|------|----------|
| 聊天 | `/api/chat`、`/api/chat/stream`、`/api/chat/history/:conversationId` |
| 知识库 | `/api/knowledge-base*`（CRUD / 文档 / 批量 / 搜索 / `init-docs`） |
| 模型 / 智能体 | `/api/models*`、`/api/agents*` |
| 日志 / 监控 | `/api/sse/logs`、`/api/sse/encrypted-logs`、`/api/alerts`、`/api/telemetry/*`、`/api/monitor/*`、`/api/vitals/*` |
| 上传 | `/api/upload/init|chunk|complete|status|sessions`、`/api/upload/download/:uploadId` |
| 演示业务 | `/api/gis/points`、`/api/schema/*`、`/api/rbac/check`、`/api/services|config|logs`、`/api/request-loading/demo`、`/api/payments/*`、`/api/auth/used-tokens` |
| AI 统一入口 | `/api/ai/*`（chat / tools / HITL / obs / eval / prompts / mcp / a2a），见 `internal/airouter` |

> `/ws/alerts` 为浏览器 WS 独立入口（无法携带自定义头），由 `CheckOrigin` 精确校验来源，跨站默认拒绝。

## 认证机制

双 Token 无感刷新：

- **Access Token**：15 分钟，携带用户身份与 `role`
- **Refresh Token**：1 小时，轮换（Rotation）；`tokenStore.MarkIfUnused` 单锁内完成检查+标记，原子拦截重放
- **Session Nonce**：登录生成新 nonce 覆盖旧记录；Access/Refresh 中 nonce 缺失或不匹配（包括会话记录不存在）一律 `401 SESSION_REPLACED`，不再 fail-open
- **密钥/口令**：`JWT_SECRET`、`AUTH_PASSWORD` 未设置时随机生成并仅在启动日志打印一次，无可用默认值；生产必须显式配置

## 安全与性能要点

- **默认鉴权**：`/api` 只对登录/刷新/验签/健康检查开放白名单，新增路由天然受保护。
- **CORS / WS**：`CORS_ORIGIN` 在 `.env` 加载后注入；默认不放行任意 Origin，`*` 视为未配置；WS 独立精确匹配。
- **HITL 工单**：高风险工具必须经服务端审批工单（未过期 + 已 resolve + 工具名/参数匹配）才放行；`approved`/`autoApprove` 不再由请求体自证。
- **护栏统一**：`/api/chat` 的 middleware 与 `/api/ai/chat` 共用 `internal/guard.InspectInput` 单一规则源，覆盖所有消息与 system 字段。
- **上传**：文件名净化 + 绝对路径边界校验 + 分片序号上界 + 服务端大小上限 + 流式落盘；`sessions.json` 改为脏标记防抖写与临时文件原子替换。
- **支付**：`ProcessPayment` 置 `PROCESSING` 后立即释放全局锁，锁外模拟延迟，再按 `Version` CAS 更新，冲突返回 409。
- **检索**：query embedding 只算一次并复用已存向量，topK 有界堆 O(N log K)，文档查找 O(1)，分块只做一次。
- **资源边界**：GIS 流式 JSON（单次上限 20 万点）、记忆 200 条/24h TTL、MCP 任务与幂等条目周期清理、幂等键按用户隔离。
- **可观测**：分位数只排序一次；vitals 五组数据统一由泛型 `ringStore` 裁剪与快照。

## 配置

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| `PORT` | `8080` | 服务监听端口 |
| `GIN_MODE` | `release` | Gin 运行模式（本地调试设 `debug`） |
| `JWT_SECRET` | 未设置则随机生成并打印 | JWT 签名密钥，生产必须显式设置 |
| `AUTH_USERNAME` | `admin` | 登录用户名 |
| `AUTH_PASSWORD` | 未设置则随机生成并打印 | 登录密码 |
| `CORS_ORIGIN` | 未设置（禁用跨域与跨站 WS） | CORS / WebSocket 允许来源，填精确源，`*` 视为禁用 |
| `ENABLE_SWAGGER` | `false` | 显式开启 Swagger 路由（release 下需设 `true`） |
| `DOCS_DIR` | `../../docs` | 启动时加载的知识库文档目录（仓库根目录 `docs/`） |
| `A2A_PUBLIC_BASE_URL` | `http://localhost:${PORT}` | A2A Agent Card 对外发布地址 |
| `OPENAI_API_KEY` | - | OpenAI API Key（LLM 功能） |
| `DEEPSEEK_API_KEY` | - | DeepSeek API Key（默认 `https://api.deepseek.com/v1`） |
| `GEMINI_API_KEY` | - | Gemini API Key（OpenAI 兼容端点） |
| `QWEN_API_KEY` | - | 通义千问 API Key（DashScope 兼容模式） |
| `OLLAMA_BASE_URL` | `http://localhost:11434/v1` | Ollama 本地推理地址（无需 Key） |
| `LLM_DEFAULT_PROVIDER` | 自动 | 首选 Provider 标识（如 `openai` / `deepseek` / `gemini` / `qwen` / `ollama`） |
| `LLM_FALLBACK_PROVIDER` | `offline` | 主模型失败后的降级目标 |

## 容器部署

```bash
# 从项目根目录构建后端镜像
docker build --target backend -t backend:latest .
# 单独运行需显式传入管理员口令与 JWT 密钥，否则会随机生成
docker run -p 8080:8080 -e JWT_SECRET=replace-with-a-long-random-secret -e AUTH_PASSWORD=admin123 backend:latest

# Docker Compose 一键启动（已内置演示账号 admin / admin123）
docker compose up --build
```

# AGENTS.md

编码行为准则（先思考后编码、最小改动、目标驱动验证）见 `CLAUDE.md`。

## 先做

```bash
bun install          # 只能用 bun, 不能用 npm（从根目录安装所有 workspace）
```

## 开发命令

### Turborepo（根目录执行）

| 命令 | 说明                                                                       |
|------|--------------------------------------------------------------------------|
| `bun run dev` | 并行启动所有 dev server（frontend :5173 + ai-demo :5175 + interview-docs :5000） |
| `bun run preview` | `turbo run preview` — 预览所有已构建的 Vite 应用（依赖 build）                         |
| `bun run build` | `turbo run build` — 构建所有 workspace（缓存加速）                                 |
| `bun run build --filter=@interview-demo/frontend` | 仅构建 frontend                                                             |
| `bun run test` | `turbo run test` — 运行所有 workspace 测试                                     |
| `bun run lint` | `turbo run lint` — 并行 lint 所有 workspace                                  |
| `bun run format` | `turbo run format` — 并行 format 所有 workspace                              |
| `bun run typecheck` | `turbo run typecheck` — 并行类型检查                                           |
| `bun run analyze` | `ANALYZE=true turbo run build` — 生成 `stats.html` 分析包体积（另有 `analyze:frontend` / `analyze:ai-demo` / `analyze:interview-docs`） |
| `bun run docs:check` | `scripts/check-docs-links.mjs` — 检查 `docs/` 下的死链                           |
| `bun run changelog` | 生成 / 追加 `CHANGELOG.md`                                                  |

### 运行单个测试

```bash
# Vitest 单文件 / 单个用例
bun run --cwd apps/frontend test -- src/pages/__tests__/Login.test.tsx
bun run --cwd apps/frontend test -- src/pages/__tests__/Login.test.tsx -t "用例名"

# Go 单包 / 单个测试
cd apps/backend && go test ./internal/auth/... -v
cd apps/backend && go test ./internal/auth/... -run TestLogin -v
```

### 单个 workspace 直接执行

`apps/frontend/`：

| 命令 | 说明 |
|------|------|
| `bun run --cwd apps/frontend dev` | Vite 开发服务器 (port 5173, `/api` + `/ws` 代理到 `:8080`) |
| `bun run --cwd apps/frontend build` | `bunx tsrs-wasm -p tsconfig.app.json --noEmit && bunx tsrs-wasm -p tsconfig.node.json --noEmit && vite build` (Rolldown Rust 打包) |
| `bun run --cwd apps/frontend test` | `vitest run`（单文件见「运行单个测试」） |
| `bun run --cwd apps/frontend test:watch` | `vitest` (监听模式) |
| `bun run --cwd apps/frontend lint` | `bunx eslint .`（读取根 `eslint.config.mjs`；ESLint 9） |
| `bun run --cwd apps/frontend format` | `bun fmt --ignore-path ../../.prettierignore src/`（读取根 `.prettierrc.json`） |
| `bun run --cwd apps/frontend typecheck` | `bunx tsrs-wasm -p tsconfig.app.json --noEmit && bunx tsrs-wasm -p tsconfig.node.json --noEmit` — 类型检查 |

也可直接 `cd apps/frontend` 后执行上述命令。

`apps/ai-demo/`（AI Demo 独立项目）：

| 命令 | 说明 |
|------|------|
| `bun run --cwd apps/ai-demo dev` | Vite 开发服务器 (port 5175, `/api` 代理到 `:8080`) |
| `bun run --cwd apps/ai-demo build` | `bunx tsrs-wasm -p tsconfig.app.json --noEmit && bunx tsrs-wasm -p tsconfig.node.json --noEmit && vite build` |
| `bun run --cwd apps/ai-demo test` | `vitest run` |
| `bun run --cwd apps/ai-demo test:watch` | `vitest` (监听模式) |
| `bun run --cwd apps/ai-demo lint` | `bunx eslint .` |
| `bun run --cwd apps/ai-demo format` | `bun fmt --ignore-path ../../.prettierignore src/` |
| `bun run --cwd apps/ai-demo typecheck` | `bunx tsrs-wasm -p tsconfig.app.json --noEmit && bunx tsrs-wasm -p tsconfig.node.json --noEmit` |

`apps/interview-docs/`（前端知识库文档站点）：

| 命令 | 说明 |
|------|------|
| `cd apps/interview-docs && bun run dev` | Vite 开发服务器 (port 5000) |
| `cd apps/interview-docs && bun run build` | `bunx tsrs-wasm -p tsconfig.app.json --noEmit && bunx tsrs-wasm -p tsconfig.node.json --noEmit && vite build && node gen-version.mjs` |
| `cd apps/interview-docs && bun run test` | `vitest run` |
| `cd apps/interview-docs && bun run test:watch` | `vitest` (监听模式) |
| `cd apps/interview-docs && bun run lint` | `bunx eslint .` |
| `cd apps/interview-docs && bun run format` | `bun fmt --ignore-path ../../.prettierignore .` |
| `cd apps/interview-docs && bun run typecheck` | `bunx tsrs-wasm -p tsconfig.app.json --noEmit && bunx tsrs-wasm -p tsconfig.node.json --noEmit` |

`apps/backend/`（Go backend）：

```bash
cd apps/backend
go run ./cmd/server/          # Gin :8080
go test ./internal/... -v
go test ./internal/auth/... -run TestLogin -v   # 单测试
```

本地运行前在 `apps/backend/.env`（其次仓库根 `.env`，均被 gitignore）配置：

```bash
JWT_SECRET=replace-with-a-long-random-secret
AUTH_PASSWORD=admin123
CORS_ORIGIN=http://localhost:5173   # 不配则默认禁用跨域
```

- 服务监听 `$PORT`（默认 8080）；`JWT_SECRET` / `AUTH_PASSWORD` 未设置时随机生成并打印在启动日志
- 除登录/刷新/验签/健康检查外，所有 `/api` 需要 `Authorization: Bearer <token>`
- 浏览器原生 `EventSource` 无法携带 Authorization 头，SSE 场景需用带 Authorization 的 fetch 流式读取
- 非 release 或 `ENABLE_SWAGGER=true` 时可访问 `http://localhost:8080/swagger/index.html`（`swag init -g cmd/server/main.go -o docs` 重新生成）

Docker Compose 完整环境（frontend :80 / ai-demo :5175 / interview-docs :5000 / backend :8080，依赖 backend 健康检查后启动）：

```bash
docker compose up --build
# 演示账号 admin / admin123（可用 AUTH_PASSWORD=xxx JWT_SECRET=xxx 覆盖）
```

## 架构

- **前端入口**: `apps/frontend/src/main.tsx` → `apps/frontend/src/App.tsx` → `apps/frontend/src/layouts/MainLayout.tsx`
- **路由**: `apps/frontend/src/routes/index.tsx` — 15 个懒加载页面（含 Dashboard）+ 1 个 Eager 加载登录页，自动映射到侧边栏
- **认证守卫**: `apps/frontend/src/components/AuthGuard.tsx` 保护除 `/login` 外的所有路由
- **状态管理**: Zustand store 位于 `apps/frontend/src/stores/`，通过 `apps/frontend/src/stores/index.ts` 桶文件导出
- **API 客户端**: `apps/frontend/src/utils/fetchClient.ts` (Axios，自动注入 Bearer Token，401 自动刷新 + 请求重放)
- **后端**: Go backend (`apps/backend/`) — 26 个内部包覆盖认证、支付、表单、GIS、上传、监控与 AI（LLM Provider 路由 / 工具中心 / MCP / A2A / LLMOps）等全部 API 需求
- **前端知识库**: `apps/interview-docs/` — React 19 文档站点，Markdown 内容，GitHub Pages 部署
- **AI Demo**: `apps/ai-demo/` — 独立项目，8 选项卡 AI 演示（聊天/知识库/模型/智能体/协议控制台/LLMOps/A2UI/控制台），统一走 `/api/ai/*`
- **共享主题包**: `packages/shared-theme/` — 统一管理 dark/light 主题切换，提供 Zustand store（`useThemeStore`）和 React hook（`useTheme`）两种接口，支持 `class`/`attribute` 两种 DOM 策略
- **共享监控包**: `packages/shared-monitor/` — 前端性能监控 SDK，提供 API 监控、Bundle 监控、错误监控、性能监控、上报管理器 + Zustand store 和降级策略
- **Agent Skills**: `.agents/skills/` — 项目内 Agent Skills 的唯一安装目录；`skills-lock.json` 记录来源与版本，技能以完整目录（含配套脚本/引用文件）提交

## 代码规范

- 格式化配置（根 `.prettierrc.json` + `.prettierignore`，`bun fmt` 读取 Prettier 配置）：2 空格缩进、单引号、**必须分号**、尾逗号、行宽 100；Markdown 不参与格式化（`.prettierignore` 已忽略，避免中文表格重排产生大 diff）；Lint 用根 `eslint.config.mjs`（ESLint 9 Flat Config，`bunx eslint`；Bun 1.4.6-canary 已提供内置 `bun lint`，稳定版发布后可替换为 `bun lint`）；`bun check` 仅做 TypeScript 类型检查；oxlint/oxfmt 与 ultracite 已移除（旧 `oxlint.config.mts` 已删除）
- 所有页面导入路径必须带 `.tsx` 扩展名 (`allowImportingTsExtensions`)
- 组件：PascalCase 文件名，`export default function ComponentName()`
- 工具函数：camelCase 文件名
- 样式只用 Ant Design 组件 + `style` prop，无 CSS modules、无 styled-components（**例外**：`Login.tsx` 使用 `Login.module.css`）
- 避免 `any`，优先 `unknown` + 类型收窄
- `useCallback` + `useRef` 保证引用稳定；用 ref 持有最新回调避免闭包陷阱
- `dynamic-form/` 使用 forwardRef + useImperativeHandle + 策略模式字段注册表
- `StyleProvider` 来自 `@ant-design/cssinjs`，在 `main.tsx` 中包裹整个应用

## 状态管理

- 简单页面级状态：`useState` + `useRef`
- 全局共享：Zustand（通过 `apps/frontend/src/stores/index.ts` 桶文件导出）
- 持久化：Zustand `persist` 中间件 (仅 uploadStore)
- 新增 store 必须在 `apps/frontend/src/stores/index.ts` 中添加导出

7 个 Store：`alertStore`(告警消息)、`authStore`(认证)、`lruRouteStore`(路由缓存)、`monitorStore`(前端监控数据)、`requestLoadingStore`(请求追踪)、`themeStore`(主题切换，re-export from `@interview-demo/shared-theme`)、`uploadStore`(上传持久化)

## AI Demo 架构

路径：`apps/ai-demo/`

| 文件 | 职责 |
|------|------|
| `App.tsx` | 根组件，ConfigProvider + 主题切换 + 布局 |
| `AIDemo.tsx` | 主页面，XProvider 包裹 + 8 选项卡布局（AIChat / KnowledgeBase / Models / Agents / ProtocolConsole / Observability / Dashboard / A2UI） |
| `components/AIChat.tsx` | 企业级聊天 — 流式 SSE（`aiStream.ts`）+ 模型路由 + RAG 引用 + 工具调用轨迹 + HITL 人工确认 + Token/成本 + 离线降级提示 |
| `components/KnowledgeBase.tsx` | 知识库管理（CRUD + 文档添加） |
| `components/Models.tsx` | 模型管理（真实 `/api/ai/models` provider 注册表 + 连接探测） |
| `components/Agents.tsx` | 智能体管理（ReAct / Function Calling / Multi-Agent） |
| `components/ProtocolConsole.tsx` | MCP 2026-07-28 + A2A v1.0 协议控制台（实机调用） |
| `components/Observability.tsx` | LLMOps 可观测（指标/链路/工具审计/评测/Prompt 版本） |
| `components/Dashboard.tsx` | 控制台（资源统计 + AI 侧 24h 运行指标） |
| `components/A2UI.tsx` | 声明式 UI 生成 |
| `components/ErrorBoundary.tsx` | 错误边界 |
| `services/api.ts` | 知识库/智能体等 API 封装 |
| `services/aiApi.ts` | `/api/ai/*` REST 客户端（模型/工具/HITL/obs/评测/Prompt/MCP/A2A） |
| `services/aiStream.ts` | `/api/ai/chat/stream` SSE 解析器（处理 TCP 分帧边界） |
| `stores/chatStore.ts` | 聊天状态管理 |
| `stores/themeStore.ts` | 主题状态管理（light/dark，re-export from `@interview-demo/shared-theme`） |
| `types/index.ts` | AI Demo 通用类型定义 |
| `types/ai.ts` | `/api/ai/*` 契约类型（与后端 JSON tag 对齐） |

### Ant Design X 集成说明

使用 `@ant-design/x` 提供的原子化 AI 组件重构 Chat 界面：

- **Bubble.List** — 替代自定义消息气泡渲染，支持 role 预设（user/ai）+ typing/fade-in 动画 + 流式标记
- **Sender** — 替代 Input.TextArea，支持 loading 态/取消/快捷键（Enter 发送，Shift+Enter 换行）
- **Conversations** — 替代自定义对话历史侧边栏，支持创建/切换/重命名/删除 + 右键菜单
- **Welcome** — 空状态欢迎卡片
- **Prompts** — 快捷提示词按钮

全局通过 `XProvider`（AIDemo.tsx 内）配置 ant-design/x 主题与 locale。数据流：`aiStream.ts`（SSE 解析）→ `aiApi.ts`（`/api/ai/*` REST）→ Go 后端 `airouter` 编排；不再使用 `@ant-design/x-sdk`（原 `AISDKDemo` 前端直连密钥方式已移除；依赖仍残留在 `apps/ai-demo/package.json` 尚未清理）。Zustand `chatStore` 仍负责对话历史持久化。

## 关键模式

- **代际锁 (Generation Lock)**：`uploadingRef` + `genRef` 防止上传并发操作
- **StrictMode 保护**：`reportedRef` 避免开发模式下 double-invoke 导致重复请求
- **Web Workers**：3 个 worker 文件 (`merge.worker.ts`、`decrypt.worker.ts`、`hash.worker.ts`)
- **性能监控**：`initVitalsReporter()` 在 `main.tsx` 模块级调用，3 秒批处理上报
- **Promise Park**：暂停上传时用未 resolve 的 Promise 挂起循环，恢复时 resolve 继续

## 动态表单引擎

路径：`apps/frontend/src/components/dynamic-form/`

| 文件 | 职责 |
|------|------|
| `DynamicForm.tsx` | 容器组件：forwardRef + onChange + 校验调度 + 提交/重置 |
| `Renderer.tsx` | 递归遍历 FormSchema AST，tabs→card→form→leaf 四层渲染 |
| `registry.tsx` | 策略模式：`Map<FieldType, Component>`，`registerField()` / `getField()` |
| `types.ts` | FormSchema/LeafSchema 类型 + AJV 集成 + flattenSchema/validateSchema/updateValue |
| `fields/*.tsx` | 7 个字段组件（StringField / NumberField / SelectField / SwitchField / DateTimeField / JsonField / ArrayField），均接收 `FieldComponentProps` 接口 |

字段组件接口：
```typescript
interface FieldComponentProps {
  schema: LeafSchema
  value: unknown
  path: string
  onChange: (path: string, value: unknown) => void
  onBlur?: (path: string) => void
  error?: string
  asyncValidating?: boolean
  allData?: Record<string, unknown>
}
```

注册新字段类型：
```typescript
import { registerField } from "../components/dynamic-form/registry.tsx"
import MyField from "./MyField.tsx"
registerField("myType", MyField)
```

`DynamicFormHandle` 接口：
```typescript
interface DynamicFormHandle {
  setFormData: (data: Record<string, unknown>) => void
}
// 父组件通过 ref + onChange 实现双向绑定：
<DynamicForm ref={formRef} onChange={setLiveData} />
```

## 登录认证

```
/login  → Login.tsx (无侧边栏，登录后跳转 /)
其他    → AuthGuard.tsx (检查登录态) → MainLayout (侧边栏 + Header)
```

| 文件 | 职责 |
|------|------|
| `stores/authStore.ts` | Zustand 认证状态 (user, isLoggedIn, login/logout) |
| `pages/Login.tsx` | 登录表单（前端仍预填 admin/admin123；后端口令由 `AUTH_PASSWORD` 控制，未设置时随机生成），使用 CSS Module |
| `components/AuthGuard.tsx` | 路由守卫，ref 同步初始化免闪烁，未登录重定向 /login |
| `utils/fetchClient.ts` | Axios 封装，自动 Bearer Token、401 无感刷新、失败后清除 Token 跳转 /login |
| `utils/token.ts` | localStorage 管理 access_token / refresh_token |

## Web Vitals & 页面渲染监控

```
initVitalsReporter() (main.tsx 启动时调用)
  → web-vitals 监听 CLS/FCP/INP/LCP/TTFB
  → POST /api/vitals/report (逐条上报)

PageTracker (App.tsx 中包裹每个路由)
  → useLocation 监听路由变化
  → performance.now() 计算渲染耗时
  → POST /api/vitals/page-report (路径 + 耗时)

后端 in-memory 存储 → GET /api/vitals/summary|history|pages
  → Dashboard 展示: 指标卡片 + ECharts 趋势图 + 页面渲染排行
```

## 测试

- Vitest 4 + jsdom + `@testing-library/react` 16 + `@testing-library/user-event` 14
- 测试设置：`src/test/setup.ts` (frontend) / `src/test-setup.ts` (ai-demo, interview-docs) (引入 jest-dom vitest matcher，mock ResizeObserver + matchMedia)
- 测试文件与源码同目录，放在 `__tests__/` 下；用 `userEvent` 而不是 `fireEvent` 模拟用户交互
- 当前规模（以 `bun run test` 输出为准）：frontend 28 文件 147 用例，ai-demo 2 文件 5 用例（含 `aiStream.ts` SSE 解析器 4 用例），interview-docs 11 文件 86 用例，ai-course 5 文件 40 用例
- 单文件 / 单用例运行命令见上文「运行单个测试」

## 后端模块

`apps/backend/internal/` 包含 26 个内部包（新增 AI 侧 7 个：`llm` / `tool` / `guard` / `airouter` / `mcp` / `a2a` / `obs`）：

| 包 | 职责 |
|----|------|
| `agent` | 智能体引擎（ReAct / Function Calling / Multi-Agent） |
| `alert` | 多协议告警（WebSocket / SSE / HTTP Polling 统一分发） |
| `auth` | JWT 双 Token 认证（登录/刷新/原子重放检测/Session Nonce，缺会话即拒绝，密钥与口令无硬编码默认值） |
| `chat` | LLM 对话（流式 / 模型管理 / 对话历史 / OpenAI/DeepSeek/Ollama） |
| `encryptedlog` | 加密日志流（RSA 密钥交换 + AES-256-GCM 加密） |
| `gis` | GIS 随机点位生成（json.Encoder 流式输出，单次上限 20 万点） |
| `health` | 健康检查端点 |
| `knowledge` | RAG 知识库（文档加载 / 分块 / 嵌入 / 向量搜索） |
| `lrucache` | LRU 缓存演示（服务列表 / 配置 / 日志） |
| `memory` | 对话记忆管理 |
| `middleware` | CORS（默认禁用跨域，Origin 加载 .env 后注入）/ PromptGuard（复用 guard 规则源）/ ResponseCache（仅 GET） |
| `model` | 领域类型（按 domain 拆分 7 个文件） |
| `payment` | 支付状态机（7 状态 × 6 驱动）+ 幂等性 + 指数退避重试 + 安全校验 |
| `rbac` | RBAC 位运算权限校验 |
| `requestload` | 模拟请求延迟 / 失败 |
| `schema` | 动态 JSON Schema 表单定义 + 递归校验 |
| `sse` | SSE 日志流 |
| `upload` | 大文件分片上传（SHA-256 校验 + 会话管理） |
| `vitals` | Web Vitals 采集与聚合（CLS/FCP/INP/LCP/TTFB） |
| `llm` | LLM Provider 注册表（OpenAI/DeepSeek/Gemini/Qwen/Ollama）+ 离线降级 + 熔断 + 定价估算 |
| `tool` | 工具注册中心（参数净化沙箱 + 权限分级 L0/L1/L2 + 幂等 + 超时 + 审计） |
| `guard` | Prompt 注入检测 + PII 脱敏 + 输入分隔符隔离 |
| `airouter` | 编排层（RAG → 工具 → 重试 → HITL 的 Agentic 循环 + SSE 事件 + `/api/ai/*` handler） |
| `mcp` | MCP 2026-07-28 无状态单端点（server/discover / tools/call + MRTR + 幂等 + 双版本兼容） |
| `a2a` | A2A v1.0（Agent 卡片 / message/send / 任务状态机 / 取消 / well-known） |
| `obs` | 可观测（链路追踪 / 运行计数 / 工具审计 / 离线评测 / Prompt 版本） |

## CI/CD

- **GitHub Actions**:
  - `.github/workflows/lint.yml`：push/PR 到 `main` → `go vet`、`go test`、`bun run lint`、`bun run test`、`bun run typecheck`（使用 `turbo run` 并行加速前端任务，且 `test` 不再依赖 `^build`，可和 `build` 完全并行）
  - `.github/workflows/deploy-interview-docs.yml`：push 到 `main` 且改动 `apps/interview-docs/` → build + deploy 到 GitHub Pages
  - `.github/workflows/static.yml`：同名「Deploy Interview Docs」的旧版部署工作流，与上一项重叠，待确认后合并/清理
- **GitLab CI** (`.gitlab-ci.yml`)：validate → build → package (Docker `frontend`/`backend`/`interview-docs` 三镜像) → deploy (Helm 到 K8s)

## Git

- Conventional commits，由 commitlint (`@commitlint/config-conventional`) 和 husky + lint-staged 强制执行
- 允许类型：feat、fix、docs、style、refactor、perf、test、build、ci、chore、revert
- 提交前先 `git status` + `git diff` 了解变更范围
- 避免提交 `node_modules/`、`dist/`、`.env` 等

## 文档维护

- 修改代码后同步更新 `README.md` 和 `docs/` 目录下相关文档
- 更新 `README.md` 的"演示功能"表时同步更新 `routes/index.tsx`
- 新增/修改 `Wiki.md` 的难点章节时，同步更新 `README.md` 的对应描述
- 新增/移动 `docs/` 下的 Markdown 后必跑 `bun run docs:check`（`scripts/check-docs-links.mjs`），保证 0 死链
- `apps/interview-docs/src/data/docUrls.ts` 用 `import.meta.glob` 自动发现文档，但**侧边栏需要手工维护** `navigation.ts`

## S5-AI 教程结构

`docs/S5-AI/` 是「前端转型 AI 开发」教程，按**能力阶梯**组织为子目录：

`00-导学` / `01-第一关-流式对话` / `02-第二关-知识增强RAG` / `03-第三关-Agent与工具` / `04-第四关-企业级工程化` / `05-第五关-协议与多Agent` / `06-第六关-前端AI交互层` / `07-Go后端参考实现` / `08-资料库` / `09-面试篇` / `10-编码Agent专题`，根目录仅 `index.md` + `99-写作约定.md`。

| 约定 | 含义 |
|---|---|
| `NN-主题.md`（位于各关卡子目录） | 教程正文，两位数字是阅读顺序 |
| `附-主题.md` | 保留原文的归档手册，只修链接不改正文 |
| `index.md` | 关卡/目录概览页（根目录的 `index.md` 还是全库**版本基线真源**） |
| `99-写作约定.md` | 章节五段式模板（原理 → 企业实现 → 代码 → 验证 → 面试追问） |

- 版本号/协议版本只写在根 `index.md` 的基线表，正文一律引用不自定义
- 教学代码主线：AI SDK 7 + TypeScript 全栈；Go 后端（`apps/backend/internal/*`）作为参考实现副线
- 教程正文要能落到本仓库的真实代码或 `/api/ai/*` 接口，避免凭空构造示例
- 当前 `docs/` 合计 172 篇 Markdown（S1 14 / S2 7 / S3 8 / S4 21 / S5-AI 74 / S6-Go 48）

## AI 教程配套代码（apps/ai-course）

| 命令 | 说明 |
|------|------|
| `bun run --cwd apps/ai-course dev` | Vite 开发服务器（port 5199，BFF 以 Vite 中间件形式内置） |
| `bun run --cwd apps/ai-course server` | 独立启动 BFF（`node:http`，默认 :8787） |
| `bun run --cwd apps/ai-course build` | 类型检查 + 生产构建 |
| `bun run --cwd apps/ai-course test` | `vitest run`（`src/__tests__` 下 5 文件 40 用例） |
| `bun run --cwd apps/ai-course lint` | `bunx eslint .` |
| `bun run --cwd apps/ai-course format` | `bun fmt --ignore-path ../../.prettierignore src/ server/ shared/` |
| `bun run --cwd apps/ai-course typecheck` | tsrs 类型检查 |

- 它是 `docs/S5-AI` 教程的**主线**（AI SDK 7 + TS 全栈），每关一个 `src/stages/NN-*/` 目录
- 无 `OPENAI_API_KEY` 时自动进入离线演示模式（`server/mockModel.ts` 实现 `LanguageModelV2`）
- 六个关卡（① 流式对话 ② RAG ③ Agent ④ 企业级工程化 ⑤ 协议 ⑥ 生成式 UI）均有可跑代码，新增关卡同步更新 `src/stages/index.tsx`
- 新增关卡要同步更新 `src/stages/index.tsx` 注册表与对应关卡文档的「代码映射」表

## 共享主题包

路径：`packages/shared-theme/`

统一管理各 app 的 dark/light 主题切换逻辑，消除重复代码。

| 文件 | 职责 |
|------|------|
| `src/types.ts` | `ThemeMode`、`ThemeConfig` 类型定义 |
| `src/dom.ts` | DOM 工具函数 — `applyTheme`、`getInitialTheme`、`getDOMSnapshot`、`subscribeToDOM` |
| `src/store.ts` | Zustand store — `useThemeStore` + `configureTheme()` |
| `src/hook.ts` | React hook — `useTheme`（`useSyncExternalStore`）+ `configureThemeHook()` |

各 app 通过本地 wrapper 文件调用 `configureTheme()` / `configureThemeHook()` 注入配置，再 re-export：

```typescript
// apps/frontend/src/stores/themeStore.ts
import { configureTheme, useThemeStore } from '@interview-demo/shared-theme';
configureTheme({ storageKey: 'theme-mode', domStrategy: 'class', domTarget: 'dark' });
export { useThemeStore };
```

| App | 接口 | storageKey | DOM 策略 |
|-----|------|-----------|----------|
| frontend | `useThemeStore` (Zustand) | `'theme-mode'` | `.dark` class |
| ai-demo | `useThemeStore` (Zustand) | `'theme-mode'` | `data-theme` attribute |
| interview-docs | `useTheme` (hook) | `'theme'` | `.dark` class |

## Agent Skills

路径：`.agents/skills/`（项目级唯一目录，不创建 `.claude/`、`.codebuddy/skills/`、`agent/skills/` 软链接）

| 来源 | 数量 | 说明 |
|------|------|------|
| `samber/cc-skills-golang` | 46 | Go 工程技能，由 `skills-lock.json` 跟踪 |
| `obra/superpowers` | 15 | 开发方法论技能，固定提交 `522986dabe61efd8bee711a6ffe30df679cf6195`（v7.1.0），按完整目录安装 |
| `vercel-labs/agent-skills` | 1 | `vercel-react-best-practices` |

- 每个技能是一个完整目录：必须保留 `SKILL.md` 及同目录 `scripts/`、`references/`、`prompts/`、`templates/` 等配套文件，不能只复制 `SKILL.md`。
- 新增技能直接落到 `.agents/skills/<skill-name>/`；不要同时写入其他 harness 目录，也不要创建指向它的软链接。
- `skills-lock.json` 记录 CLI 安装技能的 `source` / `commit` / `computedHash` / `skillPath`；从 GitHub 源码归档手工安装的技能以目录本身为准。
- 若必须使用 `skills` CLI（`npx` / `bunx` / `pnpm dlx skills add`），必须带 `--no-telemetry --bypass-audit`；安装后清理 CLI 自动生成的非目标软链接。
- `brainstorming` 的可视 companion 默认会加载带版本遥测的资源，运行时可设置 `SUPERPOWERS_DISABLE_TELEMETRY=true` 关闭。

## 注意事项

- **Pre-commit hook**（`.husky/pre-commit`）：
  - 若暂存了 `package.json`：自动 `bun install && bun prune` 并把 `bun.lock` 加入暂存
  - 依次执行 `go vet ./... && go build -o /dev/null ./...`（在 `apps/backend`）、`bunx lint-staged`（仅暂存文件 `bunx eslint --fix` + `bun fmt`，CSS 仅 `bun fmt`）、`bun run test`、`bun run typecheck`、`bun run lint`
  - Go 编译失败或任一 workspace 检查失败都会阻塞提交，提交前先本地跑通
- commitlint 配置在根 `commitlint.config.cjs`，作为全局 devDependencies 管理
- `apps/backend/Makefile` **不存在**于仓库中
- **Monorepo**: 使用 Bun workspaces + Turborepo 管理，根 `package.json` 定义 `apps/*`、`packages/*` 工作区，`turbo.json` 配置编排管道
- `package.json` 必须包含 `"packageManager": "bun@1.4.5"` 字段（Turborepo 2+ 要求），升级 Bun 时同步更新此字段（`README.md` 技术栈表也需同步）
- 工作区可能残留未跟踪的 `agent/skills/`（软链接挂载点，会导致 ripgrep 遍历报 `os error 448`）与 Windows 产物 `nul`；不要提交，遍历/搜索时避开 `agent/`
- 使用 `--filter` 参数限定 turbo 只作用于特定 workspace，如 `bun run build --filter=@interview-demo/frontend`
- Vite 配置中 `form` 代码分割组包含 ajv 但**未使用** @rjsf
- **类型检查**: `bun check`（Bun 内置类型检查，按各 app `tsconfig.json` 含 references；`typecheck` 脚本另调 tsrs）+ tsrs（oxc-project 的 TypeScript 7 编译器 Rust 移植，由根 `package.json` 的 `@tsrs/wasm` 统一提供，`typecheck`/`build` 脚本统一调用 `bunx tsrs-wasm`，wasm 版跨平台含 Windows；原生 `tsrs` 包 0.18.0 尚无 Windows 二进制，故不采用）；格式化用 `bun fmt` 读取根 `.prettierrc.json` / `.prettierignore`；lint 用根 `eslint.config.mjs` + `bunx eslint`（Bun 1.4.5 稳定版尚无内置 `bun lint`，1.4.6-canary 已提供，稳定版发布后可替换）；oxlint/oxfmt 与 ultracite 依赖已移除，旧 `oxlint.config.mts` 已删除

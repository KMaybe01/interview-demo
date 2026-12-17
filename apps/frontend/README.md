# Interview Demo — Frontend

React 19 + TypeScript 7 + Vite 8 前端 SPA，为 **16 个技术场景**（含仪表盘首页 + 15 个路由页面）提供交互界面。

## 技术栈

| 组件 | 用途 |
|------|------|
| React 19 | UI 框架（Compiler 启用，自动 memo） |
| TypeScript 7 | 类型系统（strict 模式） |
| Vite 8 + Rolldown | 构建工具（Rust bundler） |
| Ant Design 6 | UI 组件库 |
| Zustand 5 | 状态管理（persist 中间件） |
| @interview-demo/shared-theme | 共享主题包（Zustand store） |
| @interview-demo/shared-monitor | 共享前端监控 SDK（声明式埋点 + 异常/性能/API 监控） |
| React Router 7 | 路由（懒加载） |
| ECharts 6 | 图表可视化 |
| OpenLayers 10 | GIS 地图渲染 |
| AJV 8 | JSON Schema 校验 |
| Axios 1 | HTTP 客户端（统一请求层 + 自动 401 刷新） |
| react-window | 虚拟滚动 |
| web-vitals 5 | 页面性能指标采集 |
| ESLint 9 + bun fmt | Lint + Format（根 `eslint.config.mjs` / `.prettierrc.json`） |

## 项目结构

```
src/
├── main.tsx                    # React 入口 (StrictMode + BrowserRouter + StyleProvider)
├── App.tsx                     # 根组件 (ConfigProvider + Routes + AuthGuard)
├── assets/                     # 静态资源
├── components/
│   ├── AuthGuard.tsx           # 路由守卫（未认证重定向 /login）
│   ├── PageTracker.tsx         # 页面渲染性能追踪 (StrictMode 防重复)
│   ├── PageTransition.tsx      # 页面切换过渡动画
│   ├── GridDistortion.tsx      # 网格形变背景动画（Login 页）
│   └── dynamic-form/           # 自定义递归表单引擎
│       ├── DynamicForm.tsx      # 容器组件 (forwardRef + useImperativeHandle)
│       ├── Renderer.tsx         # 递归 AST 渲染器 (深度保护 + 循环引用检测)
│       ├── registry.tsx         # 策略模式字段注册表
│       ├── types.ts            # Schema 类型 + AJV 校验
│       └── fields/             # 7 个字段组件
│           ├── ArrayField.tsx
│           ├── DateTimeField.tsx
│           ├── JsonField.tsx
│           ├── NumberField.tsx
│           ├── SelectField.tsx
│           ├── StringField.tsx
│           └── SwitchField.tsx
├── layouts/
│   └── MainLayout.tsx          # 应用外壳 (Sider + Header + Content + 主题切换)
├── pages/
│   ├── Dashboard.tsx           # / 仪表盘首页
│   ├── MonitorDashboard.tsx    # /monitor 前端监控大盘
│   ├── Login.tsx               # /login CSS Module + 涟漪动画
│   ├── AlertWebSocket.tsx      # /alert-websocket 多协议告警 (WS/SSE/Polling)
│   ├── JsonSchemaForm.tsx      # /json-schema-form 动态表单 (递归引擎 + 实时 JSON)
│   ├── ChunkedUpload.tsx       # /chunked-upload 大文件断点续传
│   ├── GisRendering.tsx        # /gis-rendering GIS 点位渲染 (Cluster + BBOX)
│   ├── LogStream.tsx           # /log-stream 加密日志流解密
│   ├── LruRouteCache.tsx       # /lru-route-cache LRU 路由缓存
│   ├── LruRouteCacheConfig.tsx # LRU 缓存配置面板
│   ├── LruRouteCacheLogs.tsx   # LRU 缓存日志
│   ├── LruRouteCacheMonitor.tsx# LRU 缓存监控
│   ├── RbacPermission.tsx      # /rbac-permission RBAC 位编码权限
│   ├── RequestLoading.tsx      # /request-loading 请求加载 Signal
│   ├── SseLogStream.tsx        # /sse-log-stream SSE 日志流
│   ├── TokenRefresh.tsx        # /token-refresh 双 Token 无感刷新
│   ├── TreeDataEngine.tsx      # /tree-data-engine 树形数据引擎
│   ├── WebWorkerMerge.tsx      # /web-worker-merge Worker 分治合并
│   └── UniPay.tsx              # /unipay 统一支付中台
├── routes/
│   └── index.tsx               # 15 条路由配置（React.lazy 懒加载）
├── stores/                     # Zustand 状态管理
│   ├── authStore.ts            # 认证状态（hydrate + Token 过期自检）
│   ├── alertStore.ts           # WebSocket 告警（MAX_ALERTS=5000 防 OOM）
│   ├── lruRouteStore.ts        # LRU 路由缓存状态 (staleKeys + invalidateAll)
│   ├── monitorStore.ts         # 前端监控大盘 (shared-monitor Zustand store)
│   ├── requestLoadingStore.ts  # 请求加载追踪 (pending/resolved/rejected/cancelled)
│   ├── themeStore.ts           # 主题切换 (re-export from @interview-demo/shared-theme)
│   └── uploadStore.ts          # 分片上传状态（persist localStorage）
├── utils/
│   ├── fetchClient.ts          # 统一 HTTP 客户端（自动注入 Bearer Token + 401 无感刷新）
│   ├── token.ts                # JWT Token 管理（localStorage）
│   ├── lru.ts                  # 泛型 LRUCache 类 (Map 插入顺序淘汰)
│   ├── rbac.ts                 # RBAC 位运算工具函数 (O(1) 权限检查)
│   ├── wsTransport.ts          # WebSocket 传输层（多协议降级、心跳、背压、消息合并）
│   ├── vitalsReporter.ts       # Web Vitals 上报 (LCP/INP/CLS/TTFB/FCP)
│   ├── vitalsSnapshot.ts       # Vitals 快照采集 (Navigation/Resource Timing)
│   ├── requestResource.ts      # 请求资源追踪 (Signal 载体)
│   ├── hash.worker.ts          # SHA-256 分片哈希 Web Worker
│   ├── merge.worker.ts         # 归并排序 Web Worker (Worker Pool)
│   └── decrypt.worker.ts       # RSA 密钥生成 + AES-256-GCM 解密 Web Worker
```

## 页面与路由

| 路由 | 页面 | 核心实现 |
|------|------|----------|
| `/` | Dashboard | 仪表盘首页 |
| `/monitor` | MonitorDashboard | 前端监控大盘 (shared-monitor SDK + 声明式埋点) |
| `/login` | Login | CSS Module + 涟漪动画 |
| `/alert-websocket` | AlertWebSocket | WebSocket + SSE + Polling 三协议，二进制协议，心跳，背压，虚拟滚动 |
| `/json-schema-form` | JsonSchemaForm | 递归 AST 渲染引擎，7 字段类型，条件显隐，实时 JSON 编辑，4 层校验 |
| `/lru-route-cache` | LruRouteCache | 3 页 Tab + display:none 保活 + LRU 淘汰 + staleKeys 写失效 |
| `/rbac-permission` | RbacPermission | 6 权限位编码、5 预设角色、三层可视化联动、后端双重校验 |
| `/token-refresh` | TokenRefresh | Promise gate + 并发队列 + Rotation + Replay 检测 + 生命周期图 |
| `/sse-log-stream` | SseLogStream | ReadableStream + AbortController + RAF 节流 + 暂停/恢复 |
| `/request-loading` | RequestLoading | Signal 级别请求追踪 + 方法-路径匹配树 |
| `/tree-data-engine` | TreeDataEngine | 递归 CRUD + 拖拽排序 + 节点校验 + 批量操作 |
| `/gis-rendering` | GisRendering | OpenLayers Cluster + BBOX 裁剪 + ~50k 点 |
| `/web-worker-merge` | WebWorkerMerge | Worker Pool + 自适应分区 + 有序合并缓冲区 |
| `/log-stream` | LogStream | RSA 密钥对 + AES-256-GCM Worker 并行解密 + 虚拟滚动（10 万行） |
| `/chunked-upload` | ChunkedUpload | SHA-256 分片哈希 + 并发滑动窗口 + 暂停/恢复/停止 + 代际锁 |
| `/unipay` | UniPay | 支付状态机 (7×6) + Idempotency-Key + 指数退避 + T+1 对账 |

## 快速启动

```bash
cd apps/frontend
bun install
bun dev
```

## 构建

```bash
bun run build       # bunx tsrs-wasm 类型检查 + vite build (Rolldown)
bun run lint        # bunx eslint .（读取根 eslint.config.mjs）
bun run format      # bun fmt（读取根 .prettierrc.json / .prettierignore）
```

## 测试

```bash
bun test            # 单次运行（CI 环境）
bun run test:watch  # 监听模式（开发环境）
```

测试文件与源码保持同层 `__tests__/` 目录：

```
src/
├── test/
│   └── setup.ts             # 全局初始化（jest-dom 匹配器 + matchMedia mock）
├── utils/__tests__/         # 纯函数单元测试（token / lru / rbac / fetchClient）
├── stores/__tests__/        # Zustand store 测试（auth / theme / alert / requestLoading / lruRoute / monitor）
├── components/__tests__/    # 组件渲染测试（AuthGuard）
└── pages/__tests__/         # 页面集成测试（Login / Dashboard）
```

- 框架: **Vitest 4** + **@testing-library/react 16**
- 环境: jsdom + CSS 模块非作用域模式
- 用户事件: **@testing-library/user-event 14**（代替 fireEvent）
- 匹配器: **@testing-library/jest-dom**（toBeInTheDocument 等）

## 状态管理

7 个 Zustand store:

- **authStore** — 认证状态，hydrate + Token 过期自检
- **alertStore** — WebSocket 告警，`MAX_ALERTS=5000` 防止 OOM
- **lruRouteStore** — LRU 路由缓存 (staleKeys 写后失效 + invalidateAll)
- **monitorStore** — 前端监控大盘 (shared-monitor 共享包 Zustand store)
- **requestLoadingStore** — 请求加载追踪 (pending/resolved/rejected/cancelled)
- **themeStore** — 亮色/暗色主题（基于 `@interview-demo/shared-theme` 的 Zustand store）
- **uploadStore** — 分片上传（persist + partialize）

## Web Workers

3 个 Web Worker 处理 CPU 密集型任务：

- `hash.worker.ts` — SHA-256 增量文件哈希（Blob 原生拼接，消除二次拷贝）
- `merge.worker.ts` — 归并排序（Worker Pool + 自适应分区）
- `decrypt.worker.ts` — RSA 密钥生成 + AES-256-GCM 并行解密

## 代码质量

- **React 19 编译器** Babel 插件启用（自动 memo，40+ 组件受益）
- **ESLint 9 Flat Config + bun fmt** lint + format（根目录 `eslint.config.mjs` / `.prettierrc.json` / `.prettierignore`）
- **Husky** pre-commit hook（lint-staged）
- **commitlint** conventional commits
- **conventional-changelog** CHANGELOG 自动生成（`bun run changelog`）

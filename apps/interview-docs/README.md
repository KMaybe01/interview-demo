# 前端知识体系

React 19 文档站点，使用 Vite 8 构建，部署在 GitHub Pages。

## 技术栈

- **框架**: React 19 + TypeScript 7 (strict)
- **构建**: Vite 8 + rolldown
- **主题**: @interview-demo/shared-theme（共享主题包，useSyncExternalStore 方案）
- **路由**: React Router 8.1 (HashRouter)
- **内容**: Markdown (Vite raw glob import)
- **渲染**: react-markdown + remark-gfm + highlight.js
- **虚拟滚动**: IntersectionObserver 分片渲染（大文档仅渲染视口附近区块）
- **目录高亮**: IntersectionObserver scroll-spy，滚动时自动高亮当前章节
- **图表**: Mermaid (lazy loaded)
- **代码质量**: ESLint 9 Flat Config + bun fmt（根目录统一配置）, TypeScript strict mode

## 开发

```bash
bun dev        # 启动开发服务器
bun run build  # 构建生产版本
bun run lint   # 代码检查与格式化
bun run typecheck # 类型检查
bun test       # 运行测试
```

## 项目结构

```
src/
├── App.tsx                  # 根组件（左侧边栏 + 路由 + ErrorBoundary）
├── main.tsx                 # 入口（StrictMode + HashRouter）
├── components/
│   ├── DocPage.tsx           # 文档页面（异步加载 markdown）
│   ├── DocVirtualScroll.tsx  # 虚拟滚动（分片渲染大文档）
│   ├── Header.tsx            # 顶栏（Logo / 汉堡 / 搜索 / 主题 / GitHub）
│   ├── Sidebar.tsx           # 左侧导航侧边栏（可折叠 + 折叠态悬停浮层展开 + 可拖拽宽度 + 窄屏抽屉）
│   ├── GlobalSearch.tsx      # 全局搜索（全文索引）
│   ├── MarkdownRenderer.tsx  # Markdown 渲染（代码高亮、图片灯箱）
│   ├── MermaidDiagram.tsx    # Mermaid 图表（lazy loaded）
│   ├── HeroCanvas.tsx        # 首页粒子动画
│   ├── HomePage.tsx          # 首页（不含侧边栏）
│   ├── Outline.tsx           # 文档目录/大纲（scroll-spy 高亮）
│   ├── UpdateNotification.tsx # 版本更新提示
│   └── ErrorBoundary.tsx     # 错误边界
├── hooks/
│   ├── useTheme.ts           # 主题切换（useSyncExternalStore，基于 @interview-demo/shared-theme hook）
│   └── useSidebar.ts         # 侧边栏宽度/折叠状态（localStorage 记忆 + --sidebar-width 变量）
├── data/
│   ├── content.ts            # 内容加载（import.meta.glob）
│   └── navigation.ts         # 导航配置
├── utils/
│   ├── slugify.ts            # 标题 → anchor ID 算法
│   └── split-markdown.ts     # MD 按标题分片 + 高度预估
└── index.css                 # 全局样式（CSS 变量 + 暗色模式）
```

## 五阶段学习路径图

```mermaid
graph LR
    S1["🟢 S1 基础夯实"] --> S2["🔵 S2 框架深入"]
    S2 --> S3["🟡 S3 进阶提升"]
    S3 --> S4["🔴 S4 面试冲刺"]
    S4 --> S5["🟣 S5 AI 前沿"]
    S1 --> A["HTML5 · CSS3 · JS核心 · WebAPI · 20+手写实现"]
    S2 --> B["Vue3 · React19 · Angular21"]
    S3 --> C["浏览器原理 · 性能优化 · 工程化 · 监控埋点 · Node.js · 小程序"]
    S4 --> D["简历八股 · 深度追问"]
    S5 --> E["AI Agent · RAG · 体系化学习"]
    style S1 fill:#4caf50,color:#fff
    style S2 fill:#2196f3,color:#fff
    style S3 fill:#ff9800,color:#fff
    style S4 fill:#f44336,color:#fff
    style S5 fill:#9c27b0,color:#fff
```

## 部署

GitHub Pages 自动部署（`.github/workflows/deploy-interview-docs.yml`），构建时通过 `VITE_BASE_PATH` 环境变量覆盖 base path 为 `/interview-demo/`。

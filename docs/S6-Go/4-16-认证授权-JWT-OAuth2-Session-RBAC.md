# 篇四 · 网络与 Web 工程 · 16 认证授权：JWT / OAuth2 / Session / RBAC

> **定位**：JWT 双 Token、OAuth2/OIDC、Cookie-Session、RBAC 位运算与 CSRF/XSS 防护
> **面试权重**：🔥🔥🔥🔥 必考 ｜ **前置**：4-14
> **🔁 前端类比**：JWT ≈ 前端 localStorage token + 无感刷新；RBAC 位运算 ≈ 前端权限位掩码（perm & required）

## 🧭 核心考点

- JWT 原理与 Go 安全使用（双 Token + Session Nonce）
- OAuth2 / OIDC 落地
- Cookie-Session 与 CSRF/XSS 防护
- RBAC 位运算权限校验
- 密钥管理与脱敏

## 📑 本篇题目索引（共 5 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | JWT 的工作原理是什么？如何安全地在 Go 中使用？ | ⭐⭐⭐ | 🔥 高频 |
| Q2 | 如何防止 CSRF 和 XSS 攻击？ | ⭐⭐⭐ | 📌 常考 |
| Q3 | OAuth2 / OIDC 与 RBAC 在 Go 服务中如何落地？ | ⭐⭐⭐ | 📌 常考 |
| Q4 | 密钥如何管理？如何进行轮换与脱敏？ | ⭐⭐⭐ | 📌 常考 |
| Q5 | 如何给 API 加 HTTPS/TLS？应用直连和 Nginx 卸载怎么选？ | ⭐⭐⭐ | 📌 常考 |
---

### Q1: JWT 的工作原理是什么？如何安全地在 Go 中使用？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：Token 结构、签名算法、无状态认证、黑名单/刷新机制。

**💡 记忆关键词**：Header.Payload.Signature、短过期、Refresh Token、黑名单

**答案要点**：
- **结构**：Header.Payload.Signature，Base64 编码，不包含敏感信息。
- **签名**：使用 HS256（对称）或 RS256（非对称），Go 中推荐 `golang-jwt/jwt/v5`。
- **安全实践**：
  - 设置短过期时间（如 15 分钟），配合 Refresh Token 续期。
  - 敏感操作需二次验证。
  - 注销/踢人需引入 Redis 黑名单或版本号机制（JWT 本身无法主动失效）。

---

### Q2: 如何防止 CSRF 和 XSS 攻击？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：同源策略、Token 校验、内容安全策略。

**💡 记忆关键词**：SameSite、CSRF Token、输出转义、CSP

**答案要点**：
- **CSRF**：使用 `SameSite` Cookie 属性；表单提交携带自定义 Header 或 CSRF Token；验证 `Referer`/`Origin`。
- **XSS**：输出转义（Go `html/template` 默认转义）；设置 `Content-Security-Policy` (CSP) 头；避免 `innerHTML` 渲染不可信内容。

---

### Q3: OAuth2 / OIDC 与 RBAC 在 Go 服务中如何落地？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：授权模式选型、OIDC 与 JWT 关系、网关鉴权、RBAC 实现。

**💡 记忆关键词**：授权码 + PKCE、客户端凭证、OIDC = OAuth2 + id_token、网关校验、RBAC 位运算/Casbin

**答案要点**：
- **OAuth2 四种授权模式**：
  1. **授权码模式（Authorization Code + PKCE）**：最推荐，Web/SPA/移动端都适用；PKCE 防授权码拦截；
  2. **客户端凭证（Client Credentials）**：**服务间调用**（无用户参与）标配；
  3. **隐式模式（Implicit）**：因令牌暴露在 URL，**已废弃**，SPA 也应改用授权码 + PKCE；
  4. **密码模式**：仅遗留系统，新系统不要用。
- **OIDC = OAuth2 + 身份层**：多了 `id_token`（JWT，含 `sub`/`iss`/`aud`/`exp` 等）与 `/userinfo` 端点，用于**统一登录 SSO**；区分 **access_token（访问资源）** 与 **id_token（证明身份）** 是常见考点。
- **Go 服务落地**：
  1. **网关/中间件统一鉴权**：校验签名（JWKS 拉公钥 + 缓存）、校验 `iss`/`aud`/`exp`、解析 `scope`/`roles` 注入 context；**不要每个 handler 各写一遍**；
  2. **RBAC**：角色 → 权限集合的映射。小规模可用**位运算**（本仓库 `apps/backend/internal/rbac` 就是位运算实现：`perm & required != 0`），复杂场景用 **Casbin**（支持 RBAC/ABAC 模型与策略文件）；
  3. **细粒度授权**：数据级权限放到 repository 层强制过滤（见 Q6），不要只做接口级。
- **Token 生命周期**：access_token 短（5~15 分钟）+ refresh_token 长且可撤销（存 Redis 白名单/黑名单），配合 token 轮换与重放检测（本仓库 `apps/backend/internal/auth` 的 JWT 双 Token + Session Nonce 就是这套）。

**📝 一句话总结**：Web/移动端用授权码 + PKCE、服务间用客户端凭证；鉴权统一放网关/中间件，权限映射用位运算或 Casbin，数据级权限下推到 repository。

---

### Q4: 密钥如何管理？如何进行轮换与脱敏？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：密钥不落仓库、KMS 信封加密、轮换、日志脱敏。

**💡 记忆关键词**：环境变量/KMS/Vault、信封加密（DEK + KEK）、kid 版本轮换、日志脱敏、前端不留密钥

**答案要点**：
- **基本红线**：
  - 密钥**绝不进代码仓库与镜像**（`.env` 加入 `.gitignore`，只提交 `.env.example`）；一旦误提交要**立即轮换**（历史仍在 git 里）；
  - 配置来源优先级：**KMS/密钥服务（Vault、云 KMS/Secrets Manager）> 环境变量 > 配置文件**；配置文件最弱。
- **信封加密（Envelope Encryption）**：数据用**数据密钥 DEK** 加密，DEK 用**主密钥 KEK**（KMS 托管、不出 KMS）加密后随数据存库；解密时用 KMS 解开 DEK。好处：KMS 只承担少量密钥运算，海量数据加密不受性能限制。
- **轮换策略**：
  - 给密钥加**版本号 `kid`**，支持多密钥并存：**新数据用新密钥，旧数据渐进重加密**（可后台异步迁移）；
  - JWT 用 `kid` 支持签名密钥轮换（JWKS 里一次性发布多个公钥）；
  - 定期轮换 + 怀疑泄露时**立即轮换**，并保留旧密钥一段兼容期。
- **脱敏与最小暴露**：
  - 日志**禁止打印** token、密码、身份证、银行卡、密钥；统一在日志中间件做脱敏（正则/字段掩码）；
  - 接口返回**最小字段集**（DTO 显式声明，不要直接序列化 DB model 带上敏感字段）；
  - 错误响应不要回显内部异常与堆栈（可能含连接串、路径）。
- **🔁 前端提醒（面试常被追问）**：前端的 `VITE_*` 环境变量**会被打进产物、是明文**，因此**任何密钥都不能放前端**；前端能做的只有「不落敏感数据到 localStorage、不把 token 放 URL」。

**📝 一句话总结**：密钥进 KMS/Vault 不进仓库，用信封加密减少 KMS 压力，靠 `kid` 做多版本轮换，日志与响应双向脱敏。

---

### Q5: 如何给 API 加 HTTPS/TLS？应用直连和 Nginx 卸载怎么选？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：TLS 握手流程、证书链、Go crypto/tls、TLS 终止位置、HSTS 与 mTLS。

**💡 记忆关键词**：TLS1.2 2-RTT、TLS1.3 1-RTT、证书链、crypto/tls、Nginx 卸载 TLS、HSTS、mTLS 双向证书

**答案要点**：
- **TLS 握手（详见 7-36 Q4）**：TLS 1.2 需 2-RTT、1.3 只需 1-RTT（且 0-RTT 有重放风险，慎用）；证书链「服务端证书 → 中间 CA → 根 CA」，客户端逐级验到内置根证书。
- **Go 应用直连 TLS**：`http.ListenAndServeTLS(certFile, keyFile, handler)`；自定义用 `tls.Config`（最低版本 `MinVersion: tls.VersionTLS12`、密码套件、HTTP/2 开关）。适合「内网服务间通信、要自己控制证书轮换」的场景。
- **Nginx 卸载 TLS（生产主流）**：Nginx 持证书、`listen 443 ssl`，解密后以 **HTTP 转发**给后端应用：
  - **优点**：证书集中管理（续期只改 Nginx）、应用零证书负担、Nginx 统一做 HTTP/2、TLS 终止省应用 CPU、可复用现有 WAF/限流；
  - **代价**：内网那跳是明文（要保证内网可信，或 Nginx→应用也用 mTLS）。
- **配套**：`Strict-Transport-Security`（HSTS，强制浏览器后续只走 HTTPS）；**mTLS**（双向证书）用于服务间强认证（5-22 Q4）；证书自动化用 cert-manager / Let's Encrypt。
- **混合部署建议**：公网入口 Nginx 卸载，**内网服务间**用 mTLS 或 SPIFFE 身份——「边界解密 + 内部加密」是常见分层。

**🔁 前端类比**：Nginx 卸载 TLS 就像「网关统一处理 HTTPS，内部微服务走 HTTP」——类似前端 SSR 网关处理 cookie/安全头，内部服务假设同源可信；应用直连则像每个 Next.js 服务自己管 HTTPS。

**⚠️ 常见误区**：① 让 Go 应用直接对公网提供 TLS（证书管理、HTTP/2、性能都吃亏）；② 只加密公网那跳，内网完全明文（内网也不是法外之地）；③ 忘记 HSTS 和证书过期监控（线上证书过期事故）。

**📝 一句话总结**：TLS 1.3 仅 1-RTT、证书链验到根 CA；生产主流是 Nginx 卸载 TLS（证书集中 + 应用减负），内网服务间补 mTLS；应用直连只在内网/特殊控制场景用。

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优

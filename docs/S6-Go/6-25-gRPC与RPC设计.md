# 篇六 · 微服务、分布式与云原生 · 25 gRPC 与 RPC 设计

> **定位**：gRPC / Protobuf / HTTP/2 原理、四种流模式、拦截器与治理、与 REST 的选型边界
> **面试权重**：🔥🔥🔥🔥（微服务岗高频，RPC 设计是区分度题）｜ **前置**：6-24
> **🔁 前端类比**：proto schema ≈ TS interface/类型契约（编译期定契约、生成代码）；gRPC stream ≈ 浏览器 ReadableStream / WebSocket（持续双向的数据流）

## 🧭 核心考点

- REST/RESTful 的本质与约束，gRPC 作为 RPC 框架的定位
- Protobuf 二进制编码（varint / zigzag / wire type）与 schema 演进兼容规则（reserved）
- gRPC 四种流模式：unary / server-stream / client-stream / bidirectional
- 拦截器（interceptor）与 HTTP 中间件的对应
- 超时 / 取消 / deadline 在调用链上的传播（`context.Context`）
- 负载均衡与名称解析（name resolution）、Resolver / Picker
- TLS / mTLS 认证
- grpc-gateway：一套 proto 同时暴露 gRPC 与 REST
- gRPC 状态码 status code 体系与 HTTP 状态映射
- gRPC 与 HTTP/2 的关系、性能真相（多路复用 + 二进制）
- Go 里的最小服务端/客户端骨架
- 与 SSE / WebSocket 的场景对照（本仓库 `internal/sse`）

## 📑 本篇题目索引（共 14 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | 什么是 REST / RESTful 以及它的用途是什么？ | ⭐⭐ | 📌 常考 |
| Q2 | gRPC 和 RESTful API 的区别？Protobuf 的优势？ | ⭐⭐⭐ | 🔥 高频 |
| Q3 | Protobuf 的二进制编码原理是什么？ | ⭐⭐⭐ | 📌 常考 |
| Q4 | Protobuf schema 如何演进？reserved 与兼容规则是什么？ | ⭐⭐⭐ | 🔥 高频 |
| Q5 | gRPC 的四种流模式分别是什么？适用场景？ | ⭐⭐⭐ | 🔥 高频 |
| Q6 | gRPC 拦截器（interceptor）与 HTTP 中间件有何异同？ | ⭐⭐⭐ | 📌 常考 |
| Q7 | 超时 / 取消 / deadline 在 gRPC 中如何传播？ | ⭐⭐⭐ | 🔥 高频 |
| Q8 | gRPC 的负载均衡与名称解析怎么做？ | ⭐⭐⭐ | 📌 常考 |
| Q9 | gRPC 如何做 TLS / mTLS 认证？ | ⭐⭐ | 📌 常考 |
| Q10 | grpc-gateway 如何同时暴露 REST 与 gRPC？ | ⭐⭐⭐ | 📌 常考 |
| Q11 | gRPC 的错误码（status code）体系是怎样的？ | ⭐⭐ | 📌 常考 |
| Q12 | gRPC 与 HTTP/2 是什么关系？性能真相是什么？ | ⭐⭐⭐ | 🔥 高频 |
| Q13 | 在 Go 里写一个最小的 gRPC 服务端 / 客户端骨架。 | ⭐⭐⭐ | 🔥 高频 |
| Q14 | 本仓库为何用 SSE / WebSocket 而非 gRPC？ | ⭐⭐⭐ | 📌 常考 |

---

### Q1: 什么是 REST / RESTful 以及它的用途是什么？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：资源、HTTP 动词、无状态、统一接口、RESTful 约束。

**💡 记忆关键词**：资源、动词、无状态、统一接口、HATEOAS

**答案要点**：
- **结论**：REST（Representational State Transfer）是一种**架构风格**，不是协议或标准；用 URL 定位"资源"、用 HTTP 动词表达"操作"、用状态码表达"结果"。
- **核心约束**：
  | 约束 | 含义 |
  |---|---|
  | 资源识别 | 每个资源有唯一 URI（`/users/42`） |
  | 通过表述操作 | 客户端拿到资源的某种表示（JSON/XML） |
  | 统一接口 | 用标准方法（GET/POST/PUT/PATCH/DELETE） |
  | 无状态 | 每个请求自包含，服务端不存客户端上下文 |
  | 可缓存 / 分层系统 | 响应可缓存，架构可分层（网关/代理） |
- **RESTful**：遵循 REST 约束的 API 设计风格——面向资源而非动作，如 `GET /orders`（列表）、`POST /orders`（创建），而不是 `/getOrder`、`/createOrder`。
- **用途**：Web/开放 API 的主流形态，天然匹配 HTTP 生态、浏览器、CDN 缓存，适合对外暴露、跨平台、资源型 CRUD。

**🔁 前端类比**：前端天天写的 `fetch('/api/users/42')` 就是 REST 调用——URL 是资源地址，method 是动作；RESTful 设计就像把后端当"资源的 RESTful 路由表"，和前端路由 `/users/:id` 的心智一致。

**📝 一句话总结**：REST 是用 URI 定位资源、HTTP 动词表达操作、状态码表达结果的架构风格，RESTful API 因其简单、缓存友好、生态通用而成为对外 API 主流。

---

### Q2: gRPC 和 RESTful API 的区别？Protobuf 的优势？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：RPC vs 资源、HTTP/2、Protobuf、强类型契约、流式、选型。

**💡 记忆关键词**：RPC、HTTP/2、Protobuf、强类型、流式、内部通信

**答案要点**：
- **结论**：gRPC 是高性能 RPC 框架（调用"方法/服务"），REST 是面向"资源"的架构风格；两者不是替代关系，而是场景不同。
- **gRPC vs REST 选型对比表**：
  | 维度 | gRPC | REST / JSON |
  |---|---|---|
  | 抽象 | 调用远程方法（服务 + RPC） | 操作资源（URI + 动词） |
  | 传输 | HTTP/2（多路复用、头部压缩） | 通常 HTTP/1.1（也可 2） |
  | 序列化 | Protobuf 二进制 | JSON 文本 |
  | 契约 | `.proto` 强类型 + 代码生成 | OpenAPI / 文档约定 |
  | 流式 | 原生四种流模式 | 需 SSE / WebSocket 补救 |
  | 浏览器/调试 | 需 grpc-web / 网关，不直观 | 天然友好、curl 可测 |
  | 适用场景 | 内部微服务、低延迟高吞吐、流式 | 对外开放 API、浏览器、跨平台 |
- **Protobuf 优势**：
  - ① **更小更快**：二进制编码，比 JSON 体积小、序列化快（见 Q12）。
  - ② **强类型契约**：`.proto` 即接口定义，生成多语言代码，编译期发现字段错误。
  - ③ **向前/向后兼容**：字段编号 + reserved 规则支持平滑演进（见 Q4）。
  - ④ **原生流式与代码生成**：一次定义，服务端/客户端/多语言全生成。
- **代价**：可读性差、浏览器支持需 grpc-web/gateway、调试门槛高。
- **版本语义**：gRPC-Go 用 `google.golang.org/grpc`、protobuf 用 `google.golang.org/protobuf`，均指**当前主线版本**；grpc-gateway 为 v2。

**🔁 前端类比**：REST + JSON ≈ 前后端约定好手写 TS interface、用 fetch 传 JSON；gRPC + Protobuf ≈ 用一份 schema（类似 GraphQL SDL / proto）**自动生成**客户端类型与调用代码，类型契约更强、体积更小，但浏览器不能像 curl JSON 那样直接看。

**📝 一句话总结**：gRPC 面向方法调用、基于 HTTP/2 + Protobuf，强类型、高性能、原生流式，适合内部微服务；REST 面向资源、JSON 可读、浏览器友好，适合对外开放——选型看受众与场景。

---

### Q3: Protobuf 的二进制编码原理是什么？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：varint、zigzag、wire type、TLV、字段编号、兼容性根源。

**💡 记忆关键词**：varint、zigzag、wire type、tag-length-value、小体积

**答案要点**：
- **结论**：Protobuf 用"字段编号 + 线型 + 值"的紧凑二进制编码，没有字段名重复出现，所以比 JSON 小得多。
- **核心机制**：
  | 机制 | 说明 |
  |---|---|
  | tag | 每个字段编码为 `(field_number << 3) | wire_type`，只占 1~2 字节 |
  | varint | 整数用变长字节编码，小数字只占 1 字节（高位续位标志） |
  | zigzag | 有符号数先映射成正数（`-1→1, 0→0, 1→2`）再用 varint，避免负数占 10 字节 |
  | wire type | 0=varint、1=64bit、2=length-delimited（字符串/嵌套）、5=32bit |
- **为什么小**：JSON 是 `{"age": 18}`，键名 `age` 每个对象都重复；Protobuf 只传编号 `1` 和值 `18`，且 varint 压缩。
- **兼容性根源**：字段靠**编号**而非名字识别，所以改字段名不影响线格式，但改编号/类型会破坏兼容（见 Q4）。
- **optional 与默认值**：proto3 里标量默认零值不编码（除非 `optional`），进一步省字节。

**📝 一句话总结**：Protobuf 用 tag(varint) + wire type + 变长值编码，靠字段编号识别、小数字用 varint/zigzag 压缩，因此比 JSON 更小更快，也解释了"编号不可随意改"的兼容规则。

---

### Q4: Protobuf schema 如何演进？reserved 与兼容规则是什么？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：字段编号、reserved、兼容规则、可选字段、破坏性变更。

**💡 记忆关键词**：编号唯一、reserved、只增不改、delete 保留、兼容

**答案要点**：
- **结论**：靠"字段编号"识别的线格式决定了演进的第一原则是——**只增不改不删编号**。
- **兼容规则清单**：
  - ① **可以**：新增字段（旧端忽略未知字段）、删除字段（但编号要 reserved）、改字段名（编号不变则线格式不变）。
  - ② **禁止**：修改已有字段的编号或类型（新老端 interpreting 错位）；把字段编号换成另一个含义。
  - ③ **reserved**：删除字段后用 `reserved 3, 5;` 和 `reserved "old_name";` 占位，防止未来复用导致新旧消息串味。
    ```proto
    message User {
      int64 id = 1;
      string name = 2;
      reserved 3, 5;          // 曾删除的字段编号，永不复用
      reserved "old_field";
    }
    ```
  - ④ **未知字段**：proto3 现在保留未知字段，网关转发时不会丢；oneof 新增成员要谨慎。
- **破坏性变更**：改 int32↔int64（除 varint 兼容区间）、改 string↔bytes 某些情况可行但需评估；改用 `optional` 区分"未设置"与零值。
- **工程实践**：CI 里用 `buf breaking` / protolint 检测破坏性变更，比人工 review 可靠。

**🔁 前端类比**：proto 字段编号 ≈ 数据库主键 / TS 类型契约里的字段标识——一旦发布就不能复用或改含义；`reserved` 就像"已废弃字段的墓碑"，防止你把编号 3 从 `old_field` 偷偷改成 `new_field`，导致老客户端按旧含义解析（相当于 API 返回结构悄悄改了字段语义，前端取到错数据）。

**⚠️ 常见误区**：
- ① 删除字段后直接复用它的编号给新字段——老数据会被新字段错误解析，必须用 `reserved`。
- ② 以为改字段名会影响兼容——只要编号不变，线格式不变，安全（但生成代码/JSON 名会变，注意前端映射）。

**📝 一句话总结**：Protobuf 演进的核心是"编号即身份"——只增不复用、删除要 reserved、编号/类型不可改，配合 buf breaking 在 CI 拦截破坏性变更。

---

### Q5: gRPC 的四种流模式分别是什么？适用场景？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：unary、server-stream、client-stream、bidi、proto stream 关键字。

**💡 记忆关键词**：一元、服务端流、客户端流、双向流、stream

**答案要点**：
- **结论**：gRPC 基于 HTTP/2 原生支持四种调用模式，只需在 proto 方法参数/返回值前加 `stream`。
  ```proto
  service RouteGuide {
    rpc GetFeature(Point) returns (Feature) {}              // 一元
    rpc ListFeatures(Rectangle) returns (stream Feature) {} // 服务端流
    rpc RecordRoute(stream Point) returns (RouteSummary) {} // 客户端流
    rpc RouteChat(stream RouteNote) returns (stream RouteNote) {} // 双向流
  }
  ```
- **四种模式对比**：
  | 模式 | 请求 | 响应 | 典型场景 |
  |---|---|---|---|
  | Unary 一元 | 单个 | 单个 | 普通 CRUD、查询 |
  | Server-streaming | 单个 | 流 | 日志推送、进度、大结果集分批 |
  | Client-streaming | 流 | 单个 | 批量上传、传感器汇总 |
  | Bidirectional 双向 | 流 | 流 | 实时聊天、协同、语音流 |
- **关键认知**：流不是"多个独立请求"，而是**一条 HTTP/2 stream 上多帧消息**，复用连接、有序、共享同一个 context（取消/超时对整个流生效）。

**🔁 前端类比**：Unary ≈ 一次 `fetch`；Server-streaming ≈ `ReadableStream` / SSE 逐块读；Bidirectional ≈ `WebSocket` 双工通信；Client-streaming ≈ `WritableStream` 连续写后等一个汇总结果。gRPC 把四种都统一在同一套 HTTP/2 + 类型契约里。

**⚠️ 常见误区**：
- ① 以为流式调用是"客户端循环发了很多次 unary"——实际是一条长连接 stream，服务端能持续推。
- ② 服务端流里忘记监听 `ctx.Done()`——客户端断开后若不退出会泄漏 goroutine。

**📝 一句话总结**：gRPC 四种模式（一元 / 服务端流 / 客户端流 / 双向流）由 proto 的 `stream` 关键字声明，共享一条 HTTP/2 stream 与同一个 context，覆盖从 CRUD 到实时双向流的场景。

---

### Q6: gRPC 拦截器（interceptor）与 HTTP 中间件有何异同？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：UnaryInterceptor、StreamInterceptor、链式、metadata、与中间件对照。

**💡 记忆关键词**：拦截器、一元/流、链式、metadata、日志鉴权

**答案要点**：
- **结论**：拦截器是 gRPC 版的"中间件"，分**一元拦截器**（UnaryServerInterceptor）和**流拦截器**（StreamServerInterceptor），用 `grpc.ChainUnaryInterceptor` 串成链。
- **签名示意**：
  ```go
  // grpc-go 真实签名：req/resp 是框架固定的占位类型 interface{}
  func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo,
      handler grpc.UnaryHandler) (resp interface{}, err error)
  ```
  （这是框架签名；实际写业务拦截器时用**具体请求类型断言**收窄，不要把占位类型直接透传。）
- **能做什么**：日志、鉴权（从 metadata 取 token）、recover、限流、链路追踪、超时注入——与 HTTP 中间件职责一一对应。
- **差异点**：
  | 维度 | gRPC 拦截器 | HTTP 中间件 |
  |---|---|---|
  | 上下文载体 | `context.Context` + `metadata.MD` | `http.Request` / `gin.Context` header |
  | 类型 | 分 unary / stream 两套 | 通常一套 |
  | 数据流 | 流模式要包装 `ServerStream` | 直接读写 body |
  | 错误 | 返回 `status.Error` | 写 HTTP 状态码 |
- **客户端也有拦截器**：`grpc.WithUnaryInterceptor` 做统一 token 注入、重试、指标。

**🔁 前端类比**：gRPC 拦截器 ≈ axios 的 request/response 拦截器（统一注入 header、打日志、错误处理）；metadata ≈ HTTP header；只是 gRPC 把它做成服务端/客户端两套、且要区分一元与流。

**📝 一句话总结**：拦截器就是 gRPC 的中间件，分一元与流两套、可链式组合，用 context + metadata 传递上下文，职责与 HTTP 中间件对应但错误用 status.Error 表达。

---

### Q7: 超时 / 取消 / deadline 在 gRPC 中如何传播？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：context、deadline、cancel 传播、RPC 超时、goroutine 清理。

**💡 记忆关键词**：context.WithTimeout、deadline、cancel、DeadlineExceeded、链路传播

**答案要点**：
- **结论**：gRPC 用 `context.Context` 承载超时/取消，且会**跨网络把 deadline 传给服务端**——这是它比"各自 setTimeout"强的地方。
- **机制**：
  ```go
  ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
  defer cancel()
  resp, err := client.GetUser(ctx, &pb.GetUserRequest{Id: 42})
  ```
  - 客户端 deadline 被编码进 HTTP/2 的 `grpc-timeout` 头，服务端 `ctx` 自动带上同样的截止时间。
  - 任一端 `cancel()` 或超时，整条调用链的 `ctx.Done()` 关闭，双方都能感知并停止工作。
- **为什么必须传播**：不设 deadline 的 RPC 可能永远 hang，耗尽连接池/goroutine；级联调用时上层超时必须让下游一起停（避免"上游已放弃、下游还在跑"）。
- **错误处理**：超时返回 `codes.DeadlineExceeded`，主动取消返回 `codes.Canceled`（见 Q11）。
- **工程实践**：在拦截器里统一注入默认超时；服务端每处理一批数据检查 `ctx.Err()`，及时退出。

**⚠️ 常见误区**：
- ① 只在客户端 `context.WithTimeout` 却不在服务端检查 `ctx.Done()`——服务端不知道要停，白传了。
- ② 用 `context.Background()` 做 RPC 且不设 deadline——线上故障时会堆积请求。

**📝 一句话总结**：gRPC 用 context 携带 deadline/cancel 并通过 `grpc-timeout` 头传播到服务端，整条调用链协同超时与取消，返回 DeadlineExceeded/Canceled，是防 hang 与资源泄漏的关键。

---

### Q8: gRPC 的负载均衡与名称解析怎么做？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：name resolution、Resolver、Balancer、Picker、客户端 LB、服务发现。

**💡 记忆关键词**：Resolver、Balancer、Picker、客户端负载、服务发现

**答案要点**：
- **结论**：gRPC 做**客户端负载均衡**——客户端解析服务名得到多个后端地址，用 LB 策略挑一个建连，而非全靠中心化 LB。
- **组件链路**：
  | 组件 | 职责 |
  |---|---|
  | Resolver | 名称解析：服务名 → 若干 endpoint（对接 DNS / etcd / Nacos） |
  | Balancer | 为每个 SubConn 维护连接状态、就绪集合 |
  | Picker | 每次 RPC 从就绪连接里按策略选一个 |
- **目标格式**：`dns:///svc.example.com:9000`、`passthrough:///host:port`；自定义 scheme 可接服务发现。
- **LB 策略**：pick_first（默认，选第一个可用）、round_robin、以及一致性哈希等（grpc-go 内置 + 可扩展）。
- **与服务网格的关系**：裸 gRPC 用客户端 LB；上 Istio/Envoy 后可以把 LB/重试下沉到 sidecar，应用只连本地 proxy（见 6-28）。

**📝 一句话总结**：gRPC 靠 Resolver 把服务名解析成多地址、Balancer/Picker 做客户端负载均衡，支持对接服务发现，也可交给 Istio 等 sidecar 承担。

---

### Q9: gRPC 如何做 TLS / mTLS 认证？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：TLS、mTLS、证书、credentials、服务端/客户端身份。

**💡 记忆关键词**：TLS、mTLS、证书、credentials、双向认证

**答案要点**：
- **结论**：gRPC 基于 HTTP/2，天然走 TLS；用 `credentials` 包配置，支持单向 TLS 与双向 mTLS。
- **三种通道凭据**：
  | 方式 | 说明 |
  |---|---|
  | 不安全 | `grpc.WithTransportCredentials(insecure.NewCredentials())`（仅开发/内网） |
  | 单向 TLS | 客户端验证服务端证书，服务端提供 server cert |
  | mTLS | 双方互验证书，服务端也能确认客户端身份 |
- **服务端**：`credentials.NewTLS(&tls.Config{Certificates: ..., ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: ...})`。
- **客户端**：`credentials.NewTLS(&tls.Config{RootCAs: ..., Certificates: ...})`，并校验 `ServerName` 防中间人。
- **应用身份**：除传输层证书，还可在 metadata 里带 token/API Key，由拦截器做业务鉴权（与 HTTP Authorization header 对应）。

**⚠️ 常见误区**：
- ① 生产环境用 `insecure` 凭据，且误以为"内网就安全"。
- ② mTLS 配了客户端证书却没配服务端 `ClientCAs` / `RequireAndVerifyClientCert`——双向认证形同虚设。

**📝 一句话总结**：gRPC 用 credentials.NewTLS 配置 TLS，mTLS 通过双方互验证书实现强身份校验，业务鉴权可叠加在 metadata + 拦截器上。

---

### Q10: grpc-gateway 如何同时暴露 REST 与 gRPC？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：grpc-gateway v2、proto annotation、反向代理、一套契约两种协议。

**💡 记忆关键词**：grpc-gateway、google.api.http、反向代理、一套 proto

**答案要点**：
- **结论**：grpc-gateway（v2）是一个反向代理，读 `.proto` 里的 HTTP 映射注解，把 RESTful JSON 请求翻译成 gRPC 调用，实现"一套服务定义、双协议暴露"。
- **做法**：
  ```proto
  import "google/api/annotations.proto";
  service UserService {
    rpc GetUser(GetUserRequest) returns (User) {
      option (google.api.http) = { get: "/v1/users/{id}" };
    }
  }
  ```
  - protoc 插件生成 gateway 的 `http.Handler`，把 `/v1/users/{id}` 映射到 `GetUser`。
- **架构**：客户端（浏览器/外部）→ grpc-gateway（REST↔gRPC 转换）→ gRPC 服务；内部服务之间仍走 gRPC，低延迟强类型。
- **收益与代价**：
  - 收益：对外保留 REST 的浏览器友好与调试便利，对内享受 gRPC 的类型与性能；契约单一来源。
  - 代价：字段映射/错误码转换有细节成本；JSON↔Protobuf 有转换开销；HTTP 注解要单独维护。
- **版本语义**：grpc-gateway 为 v2（当前主线），与 `google.golang.org/protobuf` 配套。

**🔁 前端类比**：grpc-gateway ≈ 给 gRPC 服务套了一层 BFF/适配层——前端继续用熟悉的 `fetch` + JSON，网关在背后翻译成内部高效 RPC，类似前端不直接连数据库而是走中间 API。

**📝 一句话总结**：grpc-gateway v2 用 proto 的 http 注解把 REST 请求反向代理成 gRPC，实现"一套契约、对外 REST 对内 gRPC"，兼顾浏览器友好与内部性能。

---

### Q11: gRPC 的错误码（status code）体系是怎样的？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：status.Code、codes 枚举、status.Error、与 HTTP 状态映射、errors。

**💡 记忆关键词**：codes、OK、NotFound、Internal、status.Error、映射

**答案要点**：
- **结论**：gRPC 用 `google.golang.org/grpc/status` + `codes` 枚举表达错误，与 HTTP 状态码是两套体系。
- **常用 code**：`OK`(0)、`Canceled`、`DeadlineExceeded`、`InvalidArgument`、`NotFound`、`PermissionDenied`、`Unauthenticated`、`ResourceExhausted`、`Internal`、`Unavailable`、`Unimplemented` 等。
- **用法**：
  ```go
  return nil, status.Error(codes.NotFound, "user not found")
  // 带结构化详情：status.New(codes.InvalidArgument, "bad").WithDetails(...)
  ```
- **与 HTTP 映射**（grpc-gateway 会按默认规则转）：
  | gRPC code | HTTP |
  |---|---|
  | OK | 200 |
  | InvalidArgument | 400 |
  | NotFound | 404 |
  | PermissionDenied | 403 |
  | Unauthenticated | 401 |
  | Unavailable / DeadlineExceeded | 503 / 504 |
- **与 Go error 互操作**：`status.FromError(err)` 取 code；`status.Code(err)` 判断；跨服务要用 code 而非错误字符串分支（类比 `errors.Is` 的哨兵思路）。

**⚠️ 常见误区**：
- ① 把业务错误塞进 `msg` 字符串、全用 `codes.Internal`——前端/调用方无法按 code 分支处理。
- ② 直接用数字硬编码错误码——用 `codes` 常量。

**📝 一句话总结**：gRPC 用 status+codes 枚举表达错误（Canceled/DeadlineExceeded/NotFound/Internal 等），grpc-gateway 按规则映射成 HTTP 状态码，调用方应按 code 而非错误文案分支。

---

### Q12: gRPC 与 HTTP/2 是什么关系？性能真相是什么？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：HTTP/2 多路复用、头部压缩、二进制帧、Protobuf、队头阻塞、性能真相。

**💡 记忆关键词**：HTTP/2、多路复用、HPACK、二进制帧、protobuf、别吹数字

**答案要点**：
- **结论**：gRPC 强依赖 HTTP/2——多路复用、头部压缩、二进制分帧是它高性能的传输基础；Protobuf 负责应用层序列化，两者叠加才快。
- **HTTP/2 带来的收益**：
  | 特性 | 作用 |
  |---|---|
  | 多路复用 | 一条 TCP 连接并发多个 stream，避免 HTTP/1.1 队头阻塞与多连接开销 |
  | 头部压缩（HPACK） | 重复 header（metadata）增量编码，省带宽 |
  | 二进制帧 | 帧化传输、流式天然支持 |
  | 服务端推送/长连接 | 适合流式与双向场景 |
- **性能真相（别吹数字）**：
  - 快来自"HTTP/2 多路复用 + Protobuf 紧凑二进制 + 连接复用"，不是某个魔法。
  - JSON 的解析/序列化是 CPU 与体积大头，Protobuf 明显更省；但如果业务瓶颈在 DB/网络 RTT，RPC 层的收益会被稀释。
  - 与 REST/HTTP1.1 对比要同口径：相同网络、相同 payload、相同并发下谈 QPS 与 p99 才有意义（呼应 4-15 Q6 的测量口径）。
  - HTTP/2 也有局限：TCP 层队头阻塞仍在（丢包影响所有 stream），这也是 HTTP/3(QUIC) 要解决的。
- **本仓库版本基线**：Go stable 1.27.5（2026-12-08），仓库 `apps/backend/go.mod` = `go 1.27.2`；Go 1.28 处于 freeze（预计 2027-02，未发布）——写依赖时按主线版本语义，不虚构补丁号。

**🔁 前端类比**：HTTP/1.1 像浏览器对同一域名限制 6 个连接、请求排队（队头阻塞）；HTTP/2 多路复用像一条"多车道高速"，多个请求(stream)在同一连接上并行、互不排队；Protobuf 则像把 JSON 换成压缩过的二进制 payload——车道多 + 货物小，所以快。

**⚠️ 常见误区**：
- ① 把性能全归功于"gRPC 二进制"，忽略 HTTP/2 多路复用与连接复用的贡献。
- ② 脱离场景宣称"gRPC 一定比 REST 快 N 倍"——对外 API、浏览器场景 grpc-web 未必占优。

**📝 一句话总结**：gRPC 的性能来自 HTTP/2 多路复用 + 头部压缩 + Protobuf 二进制 + 连接复用，要同口径谈 QPS/p99，且业务瓶颈常在 DB/网络，别脱离场景吹倍数。

---

### Q13: 在 Go 里写一个最小的 gRPC 服务端 / 客户端骨架。

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：protoc 生成、grpc.NewServer、Register、Dial、stub 调用。

**💡 记忆关键词**：proto、protoc-gen-go、RegisterXServer、grpc.Dial、stub

**答案要点**：
- **① 定义契约**（`user.proto`，proto3）：
  ```proto
  syntax = "proto3";
  package pb;
  option go_package = "example.com/demo/pb;pb";

  service UserService {
    rpc GetUser(GetUserRequest) returns (User);
  }
  message GetUserRequest { int64 id = 1; }
  message User { int64 id = 1; string name = 2; }
  ```
- **② 生成代码**：安装 `protoc-gen-go` 与 `protoc-gen-go-grpc`（`google.golang.org/protobuf` / `google.golang.org/grpc` 当前主线版本），用 protoc 生成 `user.pb.go` 与 `user_grpc.pb.go`。
- **③ 服务端骨架**：
  ```go
  type server struct{ pb.UnimplementedUserServiceServer } // 前向兼容：新增方法不影响编译

  func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
      if req.GetId() == 0 {
          return nil, status.Error(codes.InvalidArgument, "id required")
      }
      return &pb.User{Id: req.GetId(), Name: "alice"}, nil
  }

  lis, _ := net.Listen("tcp", ":9000")
  grpcServer := grpc.NewServer()
  pb.RegisterUserServiceServer(grpcServer, &server{})
  _ = grpcServer.Serve(lis)
  ```
- **④ 客户端骨架**：
  ```go
  conn, err := grpc.NewClient("localhost:9000",
      grpc.WithTransportCredentials(insecure.NewCredentials())) // 仅开发；生产用 TLS
  if err != nil { /* handle */ }
  defer conn.Close()
  client := pb.NewUserServiceClient(conn)
  ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
  defer cancel()
  resp, err := client.GetUser(ctx, &pb.GetUserRequest{Id: 42})
  ```
- **关键点**：嵌入 `UnimplementedXServer` 保证新增 RPC 不破坏旧实现；生产禁用 `insecure`，改 TLS/mTLS；务必带 deadline。

**📝 一句话总结**：骨架就是"写 proto → protoc 生成 → 实现并注册 Server → Dial 建连拿 stub 调用"，配套 `UnimplementedXServer`、TLS 凭据与 context 超时才是可上生产的写法。

---

### Q14: 本仓库为何用 SSE / WebSocket 而非 gRPC？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：SSE、WebSocket、浏览器兼容、流式场景、选型对照、Flusher。

**💡 记忆关键词**：SSE、Flusher、浏览器友好、单向推送、场景对照

**答案要点**：
- **结论**：本仓库是"前端演示型"项目，数据要**直接在浏览器渲染**；SSE/WebSocket 天然被浏览器支持，而原生 gRPC 需要 grpc-web/网关，故实时推送场景选 SSE。
- **代码证据**：`apps/backend/internal/sse/sse.go` 的 `SSELogStream` 设置 `Content-Type: text/event-stream`，通过 `c.Writer.(interface{ Flush() })` 断言 `http.Flusher` 后 `fmt.Fprintf("data: ...\n\n")` + `Flush()` 逐条推送，并 `case <-c.Request.Context().Done()` 监听客户端断开退出。
- **对照表**：
  | 维度 | SSE（本仓库） | gRPC streaming |
  |---|---|---|
  | 传输 | HTTP/1.1 长连接，`text/event-stream` | HTTP/2 stream |
  | 方向 | 服务端→客户端单向 | 四向（含双向） |
  | 浏览器支持 | 原生 `EventSource` | 需 grpc-web / gateway |
  | 调试 | curl 直接看 | 需 grpcurl 等工具 |
  | 适合 | 日志/进度/通知推送 | 内部服务间高性能流式 |
- **选型边界**：**对外/浏览器实时推送** → SSE（简单）或 WebSocket（双向）；**内部微服务间高吞吐强类型流式** → gRPC。两者不是非此即彼，同一系统里常并存：内部 gRPC，边缘用 SSE/WebSocket 推给浏览器。
- **协议层补充**：`internal/a2a/`、`internal/mcp/` 是 HTTP/JSON 协议层（Agent 卡片、message/send、tools/call），也选择了对浏览器/生态友好的 JSON-RPC/REST 风格，与"面向浏览器演示"的定位一致。

**🔁 前端类比**：SSE ≈ 前端 `new EventSource('/sse/logs')` 监听 `onmessage`，浏览器原生、断点自动重连；gRPC stream 更像需要专门客户端库才能连的"内部高速通道"。本仓库面向浏览器教学演示，选 SSE 就是选"零门槛可被前端直接消费"。

**⚠️ 常见误区**：
- ① 认为"gRPC 支持流式就该 everywhere 用 gRPC"——忽略浏览器支持与调试成本。
- ② 用 SSE 却忘了 `Flush()` 和监听 `ctx.Done()`——数据被缓冲不实时、客户端断开后 goroutine 泄漏。

**📝 一句话总结**：本仓库面向浏览器演示，SSE 原生可用、curl 可测、经 `http.Flusher` 实时推送；gRPC 更适合内部服务间强类型高性能流式——按"受众是浏览器还是服务"选型。

---

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优

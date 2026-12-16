# 篇二 · 并发编程 · 07 context 与并发控制

> **定位**：context 取消信号传播、底层结构、内存模型与 happens-before、竞态与数据竞争、跨语言并发模型
> **面试权重**：🔥🔥🔥🔥🔥 必考 ｜ **前置**：2-05
> **🔁 前端类比**：context ≈ AbortController + signal；取消沿上下文树广播，子 context 自动继承

## 🧭 核心考点

- context 取消信号如何传播、底层结构
- 内存模型与 happens-before 保证
- 数据竞争 vs 竞态条件、-race 排查
- channel 与互斥锁的选择
- Go / Python / Rust / JS 并发模型对比

## 📑 本篇题目索引（共 10 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | `context` 是什么？取消信号如何传播？ | ⭐⭐⭐ | 🔥 高频 |
| Q2 | `context` 的底层结构是怎样的？取消是如何沿上下文树传播的？ | ⭐⭐⭐ | 🔥 高频 |
| Q3 | Go 的内存模型是什么？happens-before 有哪些保证？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q4 | 数据竞争（Data Race）与竞态条件（Race Condition）有什么区别？ | ⭐⭐⭐ | 📌 常考 |
| Q5 | 常见并发模式有哪些（fan-out/fan-in、worker pool、pipeline）？ | ⭐⭐⭐ | 🔥 高频 |
| Q6 | goroutine 泄漏的常见原因与排查手段？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q7 | channel 和互斥锁如何选择？（《100 个 Go 语言典型错误》#57） | ⭐⭐⭐ | 🔥 高频 |
| Q8 | goroutine 是协程吗？与 Python / JS 异步模型的区别？ | ⭐⭐⭐ | 📌 常考 |
| Q9 | Go / Python / Rust 并发模型对比与选型？ | ⭐⭐⭐ | 🔥 高频 |
| Q10 | `context` 的作用是什么？有哪些常见使用场景？ | ⭐⭐⭐ | 🔥 高频 |
---

### Q1: `context` 是什么？取消信号如何传播？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：四种 context、取消树、超时、值传递规范。

**💡 记忆关键词**：Background/WithCancel/WithTimeout/WithValue、父死子亡、ctx 作第一个参数、defer cancel

**答案要点**：
- **作用**：在 goroutine 树中传递**取消信号、截止时间、请求级数据**，是解决「请求取消/超时传播」的标准方案。
- **四种构造**：
  - `context.Background()`：根 context（`TODO()` 用于暂时不确定时）；
  - `WithCancel`：手动取消；
  - `WithTimeout` / `WithDeadline`：超时/到期自动取消；
  - `WithValue`：传值（**只用于请求级元数据**，如 traceID；不要用它传业务参数或可选参数）。
- **传播机制**：子 context 持有父的引用，**父 context 取消会级联取消所有子孙**；子 context 取消不影响父。
- **规范**：
  - `ctx` 作为**函数的第一个参数**，命名为 `ctx`；
  - **不要**把 context 存在结构体里（应在调用链显式传递）；
  - 派生 context 后**必须 `defer cancel()`**，否则定时器/父引用会泄漏到超时为止；
  - 下游函数应在阻塞处检查 `ctx.Done()`。

```go
func handler(ctx context.Context, userID string) error {
    ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    return queryDB(ctx, userID) // 取消信号随调用链传播到 DB 驱动
}
```

**🔁 前端类比**：`AbortController` 的 signal 可以在多层 `fetch` 间传递，Go 把它做成了贯穿标准库的 `context`。

**⚠️ 常见误区**：用 `WithValue` 传业务参数（会变成隐式耦合）；忘记 `defer cancel()`（典型泄漏源，见 Q20）。

**📝 一句话总结**：context 是「取消信号 + 截止时间 + 请求元数据」的载体，父取消级联子，ctx 放第一个参数并记得 `defer cancel()`。

---

### Q2: `context` 的底层结构是怎样的？取消是如何沿上下文树传播的？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：Context 接口四方法、四种实现、取消树、值链、防泄漏姿势。

**💡 记忆关键词**：Deadline/Done/Err/Value、emptyCtx、cancelCtx、timerCtx、valueCtx、取消树父死子亡、defer cancel、自定义 key 类型

**答案要点**：
- **Context 接口 4 个方法**：`Deadline()`（截止时间）、`Done()`（取消信号 channel）、`Err()`（取消原因）、`Value(key)`（请求级值）。
- **4 种实现**：
  - **`emptyCtx`**：`Background()`/`TODO()`，不可取消、空值；
  - **`cancelCtx`**：`Done channel + err + children map`；取消时**关闭 Done、置 err、逐个子取消**；
  - **`timerCtx`**：`cancelCtx + deadline`，**超时自动取消**；
  - **`valueCtx`**：链式 key-value，`Value` 查找**沿 parent 链向上**。
- **取消传播**：`WithCancel(parent)` 建起一棵**取消树** —— **父取消 → 所有子孙取消**；子取消不影响父。
- **防 goroutine 泄漏的标准姿势**：`ctx, cancel := context.WithCancel(...); defer cancel()`（忘记 cancel 是经典泄漏源，见 Q20）。
- **值传递规范**：`WithValue` 只传**请求级数据**（traceID、用户身份），**别传业务参数**；key 用**自定义类型**防碰撞。

**🔁 前端类比**：取消树就是 `AbortController` 的「一个 signal 控制整棵请求树」；`valueCtx` 的链式查找像原型链逐层向上，但 Go 明确反对用它传业务参数。

**⚠️ 常见误区**：只 `WithCancel` 不 `defer cancel()`（定时器与父引用泄漏到超时）；用 `WithValue` 传业务参数（隐式耦合）；用字符串作 key（可能碰撞，应用自定义类型）。

**📝 一句话总结**：context 四种实现（empty/cancel/timer/value）组成取消树与值链，父取消级联所有子孙；`defer cancel()` 防泄漏，WithValue 只传请求级数据。

---

### Q3: Go 的内存模型是什么？happens-before 有哪些保证？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：可见性、指令重排、happens-before、各并发原语的顺序保证。

**💡 记忆关键词**：可见性、重排、happens-before、channel 4 条、锁 3 条、init/go 语句、atomic 顺序一致（1.19）、Don't be clever

**答案要点**：
- **内存模型是什么**：不是「内存分配/GC」，而是描述**并发环境下多 goroutine 读写同一变量时的可见性条件**——什么条件下一个 goroutine 能读到另一个 goroutine 的写。因 CPU 指令重排 + 多级 Cache，代码不保证按书写顺序对其它 goroutine 可见。
- **happens-before**：若事件 e1 happens-before e2，则 e2「观察到」e1 的效果。**单 goroutine 内部** happens-before 顺序 = 代码书写顺序（重排不影响单 goroutine 的可观察行为）。
- **Go 明确保证的 happens-before 关系**：
  1. **init**：包 q 被包 p 导入，q 的 init 一定先于 p 的初始化；`main` 一定在所有导入包 init 之后。
  2. **goroutine**：`go` 语句的**启动** happens-before 该 goroutine 内代码执行（但 goroutine **退出无任何保证**，须靠同步原语）。
  3. **Channel（4 条）**：① 第 n 个 send → 第 n 个 receive 完成之前；② `close` → 从关闭的 channel 读到零值；③ 无缓冲：receive → send 完成之前；④ 容量 m 的缓冲：第 n 个 receive → 第 n+m 个 send 完成之前。
  4. **Mutex/RWMutex（3 条）**：第 n 次 `Unlock` → 第 n+1 次 `Lock` 返回；写锁释放 → 之后的读锁；读锁全部释放 → 之后的写锁。
  5. **WaitGroup**：`Done()` 计数值归零 → `Wait()` 返回。
  6. **Once**：`Do(f)` 中 f 的单次执行 → 任何 `Do` 返回之前。
  7. **atomic**：**Go 1.19 修订了内存模型**，明确 `sync/atomic` 的全部操作是**顺序一致（sequentially consistent）**的——即「原子操作的效果可被其它原子操作按统一全序观察到」（此前 go#5045 长期悬而未决；按仓库基线 Go 1.27，直接按新定义回答）。
- **经典反例**：`for !done {}` 忙等检查 `done` 标志 —— 即使看到 `done==true`，也可能读不到 `done` 之前的其它写（`setup()` 里先 `a="hello"` 再 `done=true`）；甚至可能一直看不到 `done` 被写而 hang。

**⚠️ 常见误区**：用原子变量或 `bool` 标志做「无锁同步」却指望它顺带保证其它变量的可见性（能保证原子变量自身，但**不等同于**让其它普通变量可见——把要一起看的变量都做成原子或用锁）；官方文档告诫 **"Don't be clever"** —— 有现成同步原语就别自己用 channel/atomic 造轮子。

**📝 一句话总结**：内存模型用 happens-before 定义跨 goroutine 的可见性；Go 保证 init/go/channel/锁/WaitGroup/Once 的顺序，atomic 自 1.19 起定义为顺序一致；goroutine 退出无保证，跨 goroutine 共享必须用同步原语。

---

### Q4: 数据竞争（Data Race）与竞态条件（Race Condition）有什么区别？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：两个易混概念的界定、-race 的能力边界、正确性层面的并发缺陷。

**💡 记忆关键词**：数据竞争=无同步的并发访问；竞态条件=结果依赖时序；-race 只能抓前者；check-then-act / TOCTOU / lost update

**答案要点**：
- **数据竞争（Data Race）**：两个以上 goroutine 并发访问同一内存，**至少一个是写**，且**没有同步顺序**——按 Go 内存模型这是**未定义行为**，`-race` 能检出。
- **竞态条件（Race Condition）**：程序的**正确性依赖事件的相对时序/调度顺序**。它**不一定是**数据竞争——即使每个变量都有锁保护，逻辑仍可能出错。典型形态：
  1. **check-then-act**：`if _, ok := m[k]; !ok { m[k] = compute() }` —— 两个 goroutine 可能同时漏检、重复计算（甚至写坏中间态）；
  2. **TOCTOU**：检查权限/库存与实际使用之间状态被改；
  3. **lost update**：读-改-写三步没包在同一临界区里，后写覆盖先写。
- **关键区别**：数据竞争是「**怎么访问**」的问题（无同步），竞态条件是「**逻辑对不对**」的问题（不变式被时序破坏）。`go test -race` **只能检出数据竞争，检不出竞态条件**。
- **消除手段的差异**：
  - 数据竞争：不共享 / 加锁 / 原子 / channel（手段见 Q5~Q16）；
  - 竞态条件：把**整个不变式**（检查 + 行动）纳入同一临界区、CAS 循环、singleflight 合并重复执行（Q22）、幂等设计（唯一键/状态机）。

```go
// 反例：map 有锁，但「检查-计算-写入」不是原子的 → 重复计算（竞态条件）
if _, ok := cache[k]; !ok {
    cache[k] = expensiveCompute() // 漏检后并发执行
}

// 正例 A：临界区覆盖整个不变式
mu.Lock()
if v, ok := cache[k]; !ok {
    v = expensiveCompute()
    cache[k] = v
}
mu.Unlock()

// 正例 B：读请求合并（singleflight，见 Q22）
v, err, _ := g.Do(k, func() (any, error) { return expensiveCompute(), nil })
```

**🔁 前端类比**：JS 单线程没有数据竞争，但竞态条件天天见——两个请求并发，「后发的先回」导致旧数据覆盖新数据（请求竞态），解法也是同一思路：给每个请求编号/用最新 key 丢弃过期响应，等价于「版本向量 / 单调序号」。

**📝 一句话总结**：数据竞争是「无同步的并发访问」（-race 可检）；竞态条件是「正确性依赖时序」（-race 检不出，要靠不变式、CAS、单飞与幂等）。

---

### Q5: 常见并发模式有哪些（fan-out/fan-in、worker pool、pipeline）？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：channel 编排、关闭责任、结果聚合、错误处理。

**💡 记忆关键词**：扇出并行、扇入合并、流水线分段、谁生产谁关闭、errgroup 收敛错误

**答案要点**：
- **Fan-out（扇出）**：多个 goroutine 从同一个输入 channel 取任务并行处理。
- **Fan-in（扇入）**：把多个输出 channel 合并到一个 channel（用 `WaitGroup` 在所有生产者结束后**关闭**结果 channel）。
- **Pipeline（流水线）**：每个 stage 是 `func(in <-chan T) <-chan U`，stage 内部起 goroutine 消费输入、产出输出，**由 stage 自己关闭输出 channel**。
- **Worker Pool**：固定数量 worker 消费任务队列（见 Q6/Q9/Q10/Q18），控制并发度并复用 goroutine。
- **错误收敛**：使用 `golang.org/x/sync/errgroup`（`WithContext` 可在首个错误时取消整组任务）。

```go
// Fan-out + Fan-in：并发处理并合并结果
func merge(cs ...<-chan int) <-chan int {
    var wg sync.WaitGroup
    out := make(chan int)
    for _, c := range cs {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                out <- v
            }
        }(c)
    }
    go func() {   // 所有生产者结束后关闭 out
        wg.Wait()
        close(out)
    }()
    return out
}
```

**📝 一句话总结**：扇出提并行、扇入做聚合、流水线分段；记住「谁生产谁关闭」，`errgroup` 收敛错误与取消。

---

### Q6: goroutine 泄漏的常见原因与排查手段？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：泄漏场景、pprof、goroutine dump、Go 1.27 新 profile。

**💡 记忆关键词**：无人接收的发送、阻塞在 nil/未关闭 channel、忘 cancel、死锁、pprof/goroutineleak

**答案要点**（**面试高频追问**）：
- **常见原因**：
  1. 向**没有接收者**的 channel 发送（或缓冲满后无人消费）→ goroutine 永久阻塞在发送；
  2. 从**永不关闭且永不发送**的 channel 接收 → 永久阻塞在接收；
  3. **提前 return 导致剩余 goroutine 卡在发送**（经典：收集结果时遇错直接返回，其余 goroutine 全泄漏）；
  4. 忘记调用 `cancel()`，导致子 context 树与定时器不释放（Q13）；
  5. 死锁（互相等待、锁顺序不一致，见 Q17）。
- **排查手段**：
  1. `pprof` 的 **goroutine profile**（`/debug/pprof/goroutine?debug=2`）看阻塞栈与数量增长；
  2. 监控 goroutine 数（`runtime.NumGoroutine()` 或 `runtime/metrics`），持续上涨即泄漏信号；
  3. `go tool trace` 看 goroutine 状态分布；
  4. **Go 1.26 实验 / Go 1.27 转正的 `goroutineleak` profile**（`/debug/pprof/goroutineleak`）可直接报告「不可能再被唤醒」的 goroutine。
- **预防**：给每个 goroutine 明确的退出路径；用 `context` 统一取消；用带缓冲 channel 或 `select + default` 兜底；单测里断言 goroutine 数不增长（完整排查案例见 Q29）。

```go
// 典型泄漏：出错提前 return，其余 goroutine 卡在 ch <- 上
for range len(ws) {
    r := <-ch
    if r.err != nil {
        return nil, r.err // 泄漏！ch 是无缓冲的
    }
}
// 修正：用 errgroup + context，或让发送方 select ctx.Done()
```

**📝 一句话总结**：泄漏 = goroutine 永远卡在「发送/接收/等锁」；用 goroutine 数监控 + pprof 定位，用 context 与明确的退出路径预防。

**💻 练手（能写代码）**：在 [总纲 §14.8](./00-总纲-学习路径与知识地图.md#14-从零写一个全栈项目动手清单) 的 `/api/ping` 基础上，写一个「后台定时推送 goroutine」，故意漏掉 `cancel()` 制造泄漏，再用 `runtime.NumGoroutine()` 前后断言复现 + 修复，亲手体会 Q13/Q29 的防复发三件套。

---

### Q7: channel 和互斥锁如何选择？（《100 个 Go 语言典型错误》#57）

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：CSP vs 共享内存、所有权传递 vs 状态保护、性能与语义权衡。

**💡 记忆关键词**：通信共享内存 vs 锁保护状态、所有权传递用 channel、短临界区用 mutex、channel 有缓冲可解耦、mutex 零分配更轻

**答案要点**：
- **两种范式**：Go 同时提供「**通过通信共享内存**」（channel，CSP）与「共享内存 + 锁」（mutex）。官方名言是倡导 channel，但**不是教条** —— 选错工具是《100 个 Go 语言典型错误》收录的高频错误。
- **选 channel 的场景**：
  1. **传递数据所有权**：把一块数据交给下游处理，之后自己不再碰（避免共享）；
  2. **生产者/消费者解耦**：channel 自带队列缓冲，天然背压（见 Q6、[2-08](./2-08-并发模式陷阱与手写并发.md)）；
  3. **可取消的等待**：`select` + `ctx.Done()` 多路超时退出（Q11），mutex 做不到；
  4. **流水线/扇出扇入**：fan-out/fan-in（见 Q19）。
- **选 mutex 的场景**：
  1. **保护既有共享状态**：一段短临界区读写 map/计数器，加锁最直接；
  2. **高频短临界区**：channel 的发送/接收有调度成本，mutex 无分配、纳秒级；
  3. **需要条件变量/读写分离**：`sync.RWMutex`/`sync.Cond` 的表达力（见 Q7/Q8）。
- **混合用法（工程常态）**：外层 `mutex` 保护 map，内层 `channel` 派发任务；或 `channel` 传指针 + 接收方独占所有权。
- **经验法则**：先问自己「我要**传所有权**还是**护状态**」—— 前者 channel，后者 mutex；数据是「流」用 channel，是「状态」用 mutex。

**🔁 前端类比**：channel ≈ MessageChannel/postMessage 的消息传递（传拷贝、解耦）；mutex ≈ 给共享对象加锁的临界区（JS 单线程没有，WebWorker + SharedArrayBuffer + Atomics 才需要）。前端转后端最要补的直觉就是「共享状态要显式加锁」。

**⚠️ 常见误区**：① 用 channel 包一切（缓冲配错就死锁，性能也差）；② 用 mutex 做跨 goroutine 的长时消息传递（持锁阻塞其他 goroutine）；③ 把「Go 推荐 channel」理解成「不许用锁」。

**📝 一句话总结**：传所有权、解耦、可取消等待选 channel；护状态、短临界区、零分配选 mutex；判断口诀「数据是流用 channel，是状态用 mutex」。

---

### Q8: goroutine 是协程吗？与 Python / JS 异步模型的区别？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：有栈/无栈协程、抢占式让出、并行 vs 并发、取消机制差异。

**💡 记忆关键词**：有栈协程 vs 无栈协程（状态机）、runtime 抢占 vs await 让出、真并行 vs 单线程并发、context vs AbortController

**答案要点**：
- **goroutine 是协程**，且是**有栈协程（stackful coroutine）**：每个 goroutine 有独立栈（2KB 起，可扩缩），运行时可在**任意函数边界**保存/恢复现场。
- 对比三种主流「轻量并发」：

| 维度 | Go goroutine | Python asyncio / JS async | Rust async（tokio） |
|------|--------------|---------------------------|---------------------|
| 协程类型 | **有栈** | **无栈**（编译为 Promise/状态机） | **无栈**（编译为 Future 状态机） |
| 让出方式 | runtime **抢占**（1.14 起信号异步抢占）+ channel/锁阻塞 | 必须 **`await`/`yield` 显式让出** | 必须 `.await` 让出 |
| 并行能力 | **真并行**（M:N，多核） | 单线程**并发**（非并行） | 多线程 work-stealing runtime |
| CPU 密集任务 | 不影响其他 goroutine | **卡死事件循环** | 需 `spawn_blocking` 或专用线程 |
| 取消机制 | `context` 语言级贯穿 | `AbortController` 手动逐层传 | 无内建，靠 drop future / `CancellationToken` |
| 栈大小 | 动态增长（2KB~1GB） | 无独立栈（宿主栈帧） | 无独立栈 |

- **迁移注意（前端最容易踩）**：`go f()` 之后**处处都是让出点**（协作调度点密），而 `await` **只在 await 处让出**。Go 代码写「共享变量要加锁」的直觉，在 JS 里根本不存在（单线程）。
- **Python 的特殊性**：CPython 的 **GIL** 让多线程无法 CPU 并行，并发主要靠 `asyncio`（IO）或 `multiprocessing`（进程）；**Python 3.13 起实验性 free-threaded 构建（PEP 703），3.14（2025-10）起转为官方支持（PEP 779 第二阶段）**，默认解释器仍带 GIL、单线程回退约 5~10%，选型时注意。

**🔁 前端类比**：`async` 函数 ≈ 「只能在 await 处挂起的协程」，事件循环 ≈ 单 P 调度器；Go 把这个模型升级为「多核 + 抢占 + 显式取消（context）」。

**📝 一句话总结**：goroutine 是有栈协程，runtime 抢占、可真并行；async/await 是无栈协程，只能在 await 处让出且单线程并发——「处处可让出」是 Go 并发思维的分水岭。

---

### Q9: Go / Python / Rust 并发模型对比与选型？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：三种并发哲学、横向对比表、面试中的选型表达（与 [6-28](./8-40-跨语言对比与技术选型.md) 互补：那里讲语言选型，这里专攻并发模型）。

**💡 记忆关键词**：Go=CSP+抢占调度、Python=GIL/asyncio/multiprocessing、Rust=所有权+async 状态机、编译期 Send/Sync

**答案要点**：

| 维度 | Go | Python | Rust |
|------|-----|--------|------|
| 并发抽象 | goroutine + channel（CSP） | 线程 + GIL / asyncio / 多进程 | async/await + `Send`/`Sync` 编译期检查 |
| 调度 | runtime 抢占式 M:N | 解释器级 GIL / 事件循环 | 无内建调度器（tokio 等用户态） |
| 数据竞争防护 | 约定 + `-race`（运行期发现） | GIL 变相「保护」（单线程执行字节码） | **编译器拒绝**非法共享（编译期） |
| 并行能力 | 真并行 | 默认不可 CPU 并行；3.14 起 free-threaded 官方支持 | 真并行 |
| 内存管理 | GC | 引用计数 + GC | 所有权/借用，**无 GC** |
| 学习曲线 | 低（并发模型极简） | 低 | **陡**（生命周期 + 异步染色） |

- **选型结论**：
  - **Go**：高并发网络服务、API 网关、云原生组件——「并发正确性靠纪律和工具（-race/pprof），工程效率优先」；
  - **Rust**：系统编程、数据库引擎、代理——「把并发安全交给编译器，`Send`/`Sync` 编译不过就别想上线」，代价是抽象成本；
  - **Python**：AI/数据/脚本——GIL 下别指望多线程并行；重并发后端通常 Go/Java 包一层，Python 做模型服务（本仓库 AI Demo 正是 `Python 训练 → Go 网关` 形态）。
- **面试表达模板**：先讲**并发模型差异**（调度者是谁、共享怎么保护、取消怎么传播）→ 再讲**因此各自适合什么**→ 最后讲**自己项目里为什么这么选 + 踩过什么坑**。

**📝 一句话总结**：Go 用「极简并发 + 运行期纪律」换工程效率，Rust 用「所有权 + 编译期检查」换极致安全，Python 靠 GIL/asyncio/多进程各管一摊——没有最好的并发模型，只有最匹配场景的。

---

### Q10: `context` 的作用是什么？有哪些常见使用场景？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：上下文传递、超时控制、取消信号、值存储。

**💡 记忆关键词**：取消信号、超时控制、链路追踪、WithValue

**答案要点**：
- 用于在 goroutine 树之间传递取消信号、超时控制和请求级数据。
- 场景：
  1. HTTP 请求超时控制（`context.WithTimeout`）。
  2. 级联取消（父请求取消，子 RPC/DB 查询自动终止）。
  3. 传递 TraceID、用户信息等请求级元数据（`context.WithValue`，但不建议传业务参数）。

**🔁 前端类比**：`context` 的取消传播 ≈ 前端 `AbortController` 把 signal 沿调用树透传；`WithValue` 放 traceId ≈ 请求拦截器里挂到请求上下文。但 Go 把「取消」做成语言级、贯穿 `net/http`/DB 驱动——前端转 Go 最该养成的新习惯是：**每个阻塞调用第一个参数传 `ctx`，并 `defer cancel()`**。

**💻 练手（能写代码）**：在 [总纲 §14.8](./00-总纲-学习路径与知识地图.md#13-编码实战路径手感训练从看懂到能写) 的 `/api/ping` 上加「耗时超 500ms 自动超时」的 handler，用 `context.WithTimeout` + `defer cancel()` 实现；并对照 1-03 Q12 与 [总纲 §13.3](./00-总纲-学习路径与知识地图.md#13-编码实战路径手感训练从看懂到能写) 验收清单。

**📝 一句话总结**：`context` 在 goroutine 树间传取消/超时/请求元数据；`WithValue` 只放 traceId 等非业务字段，`ctx` 作第一个参数并 `defer cancel()`。

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优

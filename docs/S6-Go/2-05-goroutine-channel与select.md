# 篇二 · 并发编程 · 05 goroutine、channel 与 select

> **定位**：goroutine 与线程模型、channel 底层与陷阱、select 机制
> **面试权重**：🔥🔥🔥🔥🔥 必考 ｜ **前置**：篇一
> **🔁 前端类比**：goroutine ≈ 轻量 Promise 调度单元，channel ≈ 带背压的事件队列；select ≈ Promise.race 但带阻塞等待

## 🧭 核心考点

- 进程/线程/协程与 Go 的 M:N 调度
- goroutine 与 OS 线程的区别、如何停止 goroutine
- channel 底层、无缓冲/有缓冲与五大陷阱
- channel 限流与 select 的底层机制

## 📑 本篇题目索引（共 7 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | 进程、线程、协程的关系？Go 为什么选 M:N？ | ⭐⭐ | 📌 常考 |
| Q2 | `goroutine` 和操作系统线程的区别？为什么 Go 并发更高效？ | ⭐⭐ | 🔥 高频 |
| Q3 | 如何停止一个 goroutine？ | ⭐⭐ | 🔥 高频 |
| Q4 | `channel` 的底层实现？无缓冲和有缓冲的区别？ | ⭐⭐⭐ | 🔥 高频 |
| Q5 | 使用 channel 有哪些陷阱？ | ⭐⭐⭐ | 🔥 高频 |
| Q6 | channel 缓冲有什么特点？如何用 channel 做限流？ | ⭐⭐ | 📌 常考 |
| Q7 | `select` 的底层机制与典型用法？ | ⭐⭐⭐ | 🔥 高频 |
---

### Q1: 进程、线程、协程的关系？Go 为什么选 M:N？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：三级执行单元、内核态/用户态、三种线程映射模型。

**💡 记忆关键词**：进程=资源单位、线程=调度单位、协程=用户态任务、1:1/N:1/M:N

**答案要点**：

| 维度 | 进程 | 线程 | 协程 |
|------|------|------|------|
| 定位 | 资源分配的基本单位（独立地址空间） | CPU 调度的基本单位（共享进程内存） | 用户态的轻量执行单元（runtime 调度） |
| 切换者 | 内核 | 内核 | **语言 runtime / 用户态** |
| 切换成本 | 最高（换页表、刷 TLB） | 中（保存寄存器、陷入内核） | **最低**（只保存少量寄存器） |
| 通信方式 | IPC（管道/共享内存/信号） | 共享内存 + 同步原语 | channel / 消息传递 |

- **线程的三种映射模型**：
  1. **1:1**（一个用户线程绑一个内核线程）：Linux pthread、Java Thread —— 简单，但线程数受内核限制；
  2. **N:1**（多个用户线程复用一个内核线程）：切换快，但**一个线程阻塞系统调用，全部一起阻塞**；
  3. **M:N**（M 个内核线程跑 N 个协程）：**Go 的选择** —— 兼顾并行度与成本，阻塞的协程让出工位（P），不拖累其他协程。
- Go 1.1 之前是 N:1 调度器，1.1 起重写为 M:N（GMP 模型，详见 [2-05](./3-11-GMP调度模型.md)）。

**🔁 前端类比**：浏览器「多进程 → 多线程 → 任务」三级模型同构：浏览器进程（崩溃隔离）→ 渲染进程内的 GUI / JS / 网络线程 → Event Loop 里的 task。Web Worker ≈ 线程，`async` 任务 ≈ 协程——但 JS 的「协程」由事件循环调度，Go 的 goroutine 由 runtime 调度且可多核并行。

**📝 一句话总结**：进程管资源、线程管调度、协程管轻量任务；Go 用 M:N 把几十万协程复用到少量内核线程上，是「成本」与「并行」的折中。

---

### Q2: `goroutine` 和操作系统线程的区别？为什么 Go 并发更高效？

**难度**：⭐⭐ | **频率**：🔥 高频

**考点**：用户态调度、栈成本、切换成本、GMP 初探。

**💡 记忆关键词**：2KB vs 1~8MB、用户态切换、几十万并发、M:N 映射

**答案要点**：

| 维度 | OS 线程 | goroutine |
|------|---------|-----------|
| 管理者 | 内核 | Go runtime（用户态） |
| 初始栈 | 通常 1~8MB（固定） | **约 2KB**，按需扩缩（64 位上限 1GB） |
| 切换成本 | 陷入内核、保存大量寄存器 | 仅保存少量寄存器，用户态完成 |
| 映射关系 | 1:1 | **M:N**（多个 G 复用多个 M，由 P 调度） |
| 创建成本 | 昂贵（系统调用） | 廉价（一次函数调用） |

- 单机可轻松运行**数十万** goroutine；阻塞的网络 IO 由 netpoller 接管，不占线程（详见 [2-05](./3-11-GMP调度模型.md)）。

**🔁 前端类比**：Web Worker 是 OS 线程级别的「重」并发，通常只开几个；goroutine 类似「任务」粒度，可以随手创建。JS 的单线程 Event Loop 则完全无法利用多核。

**⚠️ 常见误区**：「goroutine 廉价」不等于「可以随便起不管」——泄漏的 goroutine 一样会吃内存、吃调度、拖垮 GC（见 Q20）。

**📝 一句话总结**：goroutine 是 runtime 管理的用户态协程，2KB 起栈 + M:N 调度，所以「便宜到可以随手开」。

---

### Q3: 如何停止一个 goroutine？

**难度**：⭐⭐ | **频率**：🔥 高频

**考点**：协作式退出、context、channel 信号、无外部强杀。

**💡 记忆关键词**：不能外部强杀、函数返回 / channel / context、协作式退出

**答案要点**：
- **Go 没有「从外部杀死 goroutine」的 API**，设计哲学是**协作式退出**：让 goroutine 自己检查退出信号并返回。
- 三种常用方式：
  1. **函数自然返回**：最简单，任务跑完即退出。
  2. **channel 信号**：`done := make(chan struct{})`，`close(done)` 广播退出（**关闭 channel 会唤醒所有接收者**，这是广播的惯用法）。
  3. **`context` 取消**（推荐）：`context.WithCancel` / `WithTimeout`，可层层传播，适合 goroutine 树与请求链路。
- **注意**：退出时要释放资源（`defer close` / `defer cancel()`），避免泄漏。

```go
// 1) channel 广播退出
done := make(chan struct{})
go func() {
    defer wg.Done()
    ticker := time.NewTicker(time.Second)
    defer ticker.Stop()
    for {
        select {
        case <-done:
            return
        case <-ticker.C:
            doWork()
        }
    }
}()
close(done) // 一次关闭，所有监听者退出

// 2) context 取消（推荐：可超时、可级联）
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel() // 务必调用，否则定时器资源泄漏到超时为止
go func() {
    for {
        select {
        case <-ctx.Done():
            return // ctx.Err() 可知是 Canceled 还是 DeadlineExceeded
        default:
            doWork()
        }
    }
}()
```

**🔁 前端类比**：就是 `AbortController.abort()` → `fetch` 的 `signal` → 请求中断，Go 里把这个模式标准化成了 `context` 并贯穿标准库。

**📝 一句话总结**：goroutine 只能「劝退」不能「强杀」——用 `context` 或关闭 channel 通知它自己返回。

---

### Q4: `channel` 的底层实现？无缓冲和有缓冲的区别？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：`hchan` 结构、环形缓冲、sendq/recvq、阻塞唤醒。

**💡 记忆关键词**：hchan、环形缓冲区、sendq/recvq、同步 vs 异步

**答案要点**：
- 底层是 `runtime.hchan`，核心字段：`buf`（环形缓冲区）、`sendx/recvx`（读写下标）、`lock`、`sendq`/`recvq`（阻塞在该 channel 上的 goroutine 等待队列，元素是 `sudog`）。
- **无缓冲**（`make(chan T)`）：**同步通信**，发送方与接收方必须同时就绪才完成交接（直接把数据从发送 G 拷贝给接收 G），否则阻塞。
- **有缓冲**（`make(chan T, n)`）：**异步通信**，缓冲区未满即可发送、未空即可接收；满则发送阻塞，空则接收阻塞。
- **关闭语义**：`close(ch)` 后不能再发送（panic），接收会立即得到零值 + `ok == false`；关闭会唤醒所有等待的 goroutine。

```mermaid
graph LR
    subgraph hchan["hchan 结构"]
        Q["环形缓冲区 ringbuf"]
        L["互斥锁 lock"]
        SD["发送等待队列 sendq"]
        RD["接收等待队列 recvq"]
    end
    G1["Goroutine A"] -->|"ch <- v"| Q
    Q -->|"<- ch"| G2["Goroutine B"]
    SD -. 阻塞等待 .-> G1
    RD -. 阻塞等待 .-> G2
```

**📝 一句话总结**：`hchan` = 环形缓冲 + 两等待队列 + 一把锁；无缓冲是「一手交钱一手交货」，有缓冲是「放货架上」。

---

### Q5: 使用 channel 有哪些陷阱？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：nil/已关闭 channel、重复关闭、零值接收、循环 defer。

**💡 记忆关键词**：nil 永久阻塞、关后发送 panic、重复关闭 panic、关后收零值、谁发送谁关闭

**答案要点**（**面试常要求一口气说出**）：
1. 向 **nil channel** 发送或接收会**永久阻塞**（`var ch chan int; ch <- 1` 死锁）——但 `select` 中把 channel 置 nil 可「禁用」某个 case，这是有用的技巧。
2. 向**已关闭**的 channel 发送会 **panic**。
3. 从**已关闭**的 channel 接收会立即返回**零值**，必须用 `v, ok := <-ch` 判断。
4. **重复关闭** channel 会 **panic**；关闭 nil channel 也 panic。
5. 在**循环里** `defer close(ch)` 会延迟到函数返回才执行，易造成资源长时间不释放。
6. **责任约定**：**由发送方关闭** channel（或唯一的生产者关闭），不要在多个 goroutine 中随意关闭。

```go
// 安全读取：判断通道是否关闭
if v, ok := <-ch; ok {
    fmt.Println("收到:", v)
} else {
    fmt.Println("通道已关闭")
}

// 非阻塞收发（select + default）
select {
case ch <- 42:
    fmt.Println("发送成功")
default:
    fmt.Println("缓冲已满，丢弃或降级")
}
```

**⚠️ 加分点**：`for v := range ch` 会在 channel 关闭且缓冲排空后自动退出，是最安全的消费写法。

**📝 一句话总结**：nil 阻塞、关闭后发送 panic、重复关闭 panic、关闭后收零值——记住「发送方负责关闭」。

---

### Q6: channel 缓冲有什么特点？如何用 channel 做限流？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：背压、并发度控制、信号量模式。

**💡 记忆关键词**：背压、缓冲即并发额度、semaphore、worker pool

**答案要点**：
- **无缓冲**用于同步协调（等待某事件、交接所有权）；**有缓冲**用于解耦生产/消费速度、做任务队列。
- **背压（Backpressure）**：缓冲满时发送方阻塞，天然限制上游速度，防止把内存打爆。
- **限流/并发度控制**：用「带缓冲 channel 当信号量」——获取额度发送、释放额度接收（更完整的信号量见 Q9）。

```go
// 用缓冲 channel 控制最大并发数（信号量模式）
sem := make(chan struct{}, 10) // 最多 10 个并发
for _, task := range tasks {
    sem <- struct{}{} // 占一个坑，满了就阻塞（背压）
    go func(t Task) {
        defer func() { <-sem }() // 释放
        process(t)
    }(task)
}
// 等待全部完成：再填满信号量说明所有 goroutine 都已释放
for i := 0; i < cap(sem); i++ {
    sem <- struct{}{}
}
```

**📝 一句话总结**：缓冲 channel 既是队列也是并发额度，用「发送占坑、接收放坑」就是最简单的并发限流。

---

### Q7: `select` 的底层机制与典型用法？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：多路复用、随机选择、超时与心跳、nil channel 禁用 case。

**💡 记忆关键词**：同时就绪随机选、default 非阻塞、time.After 超时、nil 禁用分支

**答案要点**：
- `select` 同时监听多个 channel 操作；**若多个 case 同时就绪，会随机选一个**（避免饿死）。
- 无 `default` 且都未就绪 → 阻塞；有 `default` → 立即返回，实现非阻塞收发。
- 典型用法：
  1. **超时控制**：`case <-time.After(d)`（注意：在循环里用 `time.After` 会每次新建定时器，长时间循环应改用 `time.NewTimer` + `Reset`）；
  2. **退出信号**：`case <-ctx.Done()`；
  3. **心跳/定时**：`case <-ticker.C`；
  4. **禁用分支**：把某个 channel 置为 `nil`，对应 case 永远不就绪（常用在「消费完就不再消费」的场景）。

```go
func doWithTimeout(ctx context.Context, d time.Duration) error {
    timer := time.NewTimer(d)
    defer timer.Stop()
    select {
    case r := <-resultCh:
        return handle(r)
    case <-ctx.Done():
        return ctx.Err() // 上游取消
    case <-timer.C:
        return errors.New("timeout")
    }
}
```

**📝 一句话总结**：select 是 Go 的「事件循环」——多 case 就绪时随机选，`default` 变非阻塞，`nil` 通道可禁用分支。

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优

# 篇二 · 并发编程 · 06 sync 包与同步原语

> **定位**：Mutex/RWMutex、WaitGroup/Once/Cond/Pool/Map、信号量与原子操作
> **面试权重**：🔥🔥🔥🔥 必考 ｜ **前置**：2-05
> **🔁 前端类比**：sync.Mutex ≈ 手动版「互斥锁」，原子操作 ≈ JS 的 Atomics；都要靠 -race 验证

## 🧭 核心考点

- Mutex / RWMutex 的状态、正常/饥饿模式与选型
- WaitGroup / Once / Cond / Pool / Map 的适用场景
- 信号量实现与原子操作 / CAS vs 锁
- sync 原语的底层状态机

## 📑 本篇题目索引（共 18 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | `sync.Mutex` / `RWMutex` 有什么特点？ | ⭐⭐⭐ | 🔥 高频 |
| Q2 | `sync` 包里 `WaitGroup` / `Once` / `Cond` / `Pool` / `Map` 分别用在哪？ | ⭐⭐⭐ | 🔥 高频 |
| Q3 | 信号量（Semaphore）是什么？Go 里如何实现？ | ⭐⭐⭐ | 📌 常考 |
| Q4 | 原子操作 vs 锁怎么选？什么是无锁编程？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q5 | Mutex 几种状态 | ⭐⭐⭐⭐ | 📌 常考 |
| Q6 | Mutex 正常模式和饥饿模式 | ⭐⭐⭐⭐ | 📌 常考 |
| Q7 | Mutex 允许自旋的条件 | ⭐⭐⭐ | 📖 了解 |
| Q8 | RWMutex 实现 | ⭐⭐⭐ | 📌 常考 |
| Q9 | RWMutex 注意事项 | ⭐⭐⭐ | 📌 常考 |
| Q10 | Cond 是什么 | ⭐⭐ | 📖 了解 |
| Q11 | Broadcast 和 Signal 区别 | ⭐⭐ | 📖 了解 |
| Q12 | Cond 中 Wait 使用 | ⭐⭐ | 📖 了解 |
| Q13 | WaitGroup 用法 | ⭐⭐ | 🔥 高频 |
| Q14 | WaitGroup 实现原理 | ⭐⭐⭐ | 📌 常考 |
| Q15 | 什么是 sync.Once | ⭐⭐ | 🔥 高频 |
| Q16 | 什么操作叫做原子操作 | ⭐⭐ | 📌 常考 |
| Q17 | 原子操作和锁的区别 | ⭐⭐ | 📌 常考 |
| Q18 | 什么是 CAS | ⭐⭐⭐ | 📌 常考 |
---

### Q1: `sync.Mutex` / `RWMutex` 有什么特点？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：互斥/读写锁、不可重入、饥饿模式、TryLock、锁粒度。

**💡 记忆关键词**：不可重入、正常模式+饥饿模式、RLock 可并发读、defer 解锁、锁粒度

**答案要点**：
- `sync.Mutex`：同一时刻只允许一个 goroutine 进入临界区。**不可重入**（同一 goroutine 重复 Lock 会死锁，见 Q17）。
- 内部有**正常模式**（自旋 + FIFO 排队，吞吐优先）与**饥饿模式**（等待超过 1ms 直接移交锁，防止尾部延迟），解锁时在这两种模式间切换。
- `sync.RWMutex`：允许多个读并发，**写独占且阻塞所有读**；适合**读多写少**。
- Go 1.18+ 提供 `TryLock()`（拿不到立即返回 false，**不要用它做自旋**）。
- **实践**：
  - 用 `defer mu.Unlock()` 保证释放；
  - **缩小临界区**（不要在锁内做 IO / 调用外部函数）；
  - 锁不要拷贝（复制含锁的结构体会导致锁失效，`go vet` 的 `copylock` 会报警）。

```go
var mu sync.Mutex
var counter int

func Inc() {
    mu.Lock()
    defer mu.Unlock()
    counter++
}

var rw sync.RWMutex
var cache = map[string]string{}

func Get(k string) string {
    rw.RLock()
    defer rw.RUnlock()
    return cache[k]
}

func Set(k, v string) {
    rw.Lock()
    defer rw.Unlock()
    cache[k] = v
}
```

**📝 一句话总结**：Mutex 互斥且不可重入，RWMutex 适合读多写少；锁要小粒度、别拷贝、别在锁里做 IO。

---

### Q2: `sync` 包里 `WaitGroup` / `Once` / `Cond` / `Pool` / `Map` 分别用在哪？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：并发原语选型、各自适用与不适用场景。

**💡 记忆关键词**：WaitGroup 等一组、Once 只一次、Cond 等条件、Pool 复用对象、Map 读多写少/键稳定

**答案要点**：

| 原语 | 用途 | 要点与坑 |
|------|------|----------|
| `WaitGroup` | 等待一组 goroutine 结束 | `Add` 要在启动 goroutine **之前**调用；`Wait` 与 `Add` 并发调用是数据竞争；Go 1.25 有 `wg.Go(f)` 简化写法 |
| `Once` | 只执行一次（单例、惰性初始化） | `Do` 内的 panic 也会标记为已执行 |
| `Cond` | 等待某个条件成立（比 `for + sleep` 高效） | 必须配合锁使用，且用 `for` 循环检查条件（防止虚假唤醒） |
| `Pool` | 复用临时对象，降低 GC 压力 | 取出的对象**必须重置**；Pool 中的对象**随时可能被 GC 回收**，不能当缓存用 |
| `Map` | 并发安全 map | 适合**读多写少**或**键集合稳定**（如每个 goroutine 写自己的键）；频繁写新键时不如 `RWMutex + map` |

```go
// WaitGroup：并发抓取并聚合
var wg sync.WaitGroup
results := make([]Result, len(urls))
for i, u := range urls {
    wg.Add(1)
    go func(i int, u string) {
        defer wg.Done()
        results[i] = fetch(u) // 各写各的下标，无竞争
    }(i, u)
}
wg.Wait()

// sync.Pool：复用 buffer
var bufPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}
buf := bufPool.Get().(*bytes.Buffer)
buf.Reset()          // 必须重置
defer bufPool.Put(buf)
```

**📝 一句话总结**：等一组用 WaitGroup，只一次用 Once，等条件用 Cond，省 GC 用 Pool，并发 map 优先看读写比再决定 sync.Map 还是 RWMutex+map。

---

### Q3: 信号量（Semaphore）是什么？Go 里如何实现？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：P/V 操作、计数信号量、`semaphore.Weighted`、channel 实现、资源控制。

**💡 记忆关键词**：P 获取 V 释放、控制 N 个资源、Weighted、buffered chan、请求多少释放多少

**答案要点**：
- **概念**：信号量是控制「多个 goroutine 同时访问**一组资源**」的并发原语（Dijkstra 1963 提出）。**P 操作**（acquire/wait）请求资源、计数减 1；**V 操作**（release/signal）释放资源、计数加 1。计数为 0 时 P 阻塞。
- **计数 vs 二进制信号量**：计数可为任意整数（如连接池大小 10）；二进位信号量（0/1）就等价于互斥锁。
- **Go 实现方式一：官方扩展库 `golang.org/x/sync/semaphore`**：
  - 类型 `Weighted`，字段 `{size, cur, mu, waiters(list.List)}`；
  - `Acquire(ctx, n)`（一次可请求**多个**资源，带 context 可取消/超时）、`Release(n)`、`TryAcquire(n)`（不阻塞）；
  - `notifyWaiters` 按 **FIFO** 唤醒，避免饥饿。
- **实现方式二：带缓冲 channel**（`make(chan struct{}, n)`）：发送占坑、接收释放 —— 最简单，但**一次只能请求一个资源**（`Weighted` 的优势是 `Acquire(ctx, n)` 一次拿多个）。
- **常见错误**：① 请求了忘记释放；② 释放从未请求的资源（`Release` 超量会 panic）；③ 长期持有不需要的资源；④ 请求数超过 `size` 永远阻塞。
- **典型场景**：Worker Pool 并发度控制、连接池、限流（配合 Q6、Q18）。

```go
sema := semaphore.NewWeighted(10)            // 最多 10 个并发
if err := sema.Acquire(ctx, 1); err != nil { return }
go func() {
    defer sema.Release(1)
    doWork()
}()
```

**🔁 前端类比**：类似「并发限制的 p-limit」——用一个计数器限制同时进行的异步任务数量，满了就排队。

**📝 一句话总结**：信号量控制「N 个资源」的并发访问，P/V 对应 acquire/release；Go 用 `semaphore.Weighted`（可一次拿多个、带 ctx）或 buffered channel（简单但只能拿一个）实现。

---

### Q4: 原子操作 vs 锁怎么选？什么是无锁编程？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：CAS、无锁/等待无关、ABA、性能与可读性权衡。

**💡 记忆关键词**：简单变量用原子、复合操作用锁、CAS 循环、ABA 用版本号、lock-free ≠ wait-free、先写对再优化

**答案要点**：
- **原子操作**（`sync/atomic`）：适用于**单个变量**的读写、自增、CAS（如计数器、状态标志）。Go 1.19 起推荐**类型化 API**（`atomic.Int64` / `atomic.Bool` / `atomic.Pointer[T]`），零值可用、避免类型错误。
- **锁**：适用于**多个变量的复合不变式**或临界区包含一段逻辑。原子操作无法保证多步操作的整体原子性。
- **无锁编程（Lock-free）**：不靠互斥锁，而靠 **CAS 自旋**保证正确性：
  - **lock-free**：系统整体一定有进展（不保证单个线程不停步）；
  - **wait-free**：每个线程都能在有限步内完成（更强，如计数器自增）。

```go
// CAS 循环模板：无锁累加
for {
    old := counter.Load()
    if counter.CompareAndSwap(old, old+1) {
        break
    }
    // CAS 失败说明被别人改了，重试
}
```

- **ABA 问题**：CAS 只比对「值」，值可能从 A 改成 B 又改回 A，导致 CAS 误判「没变过」。Go 无内建 tagged pointer，常用**版本号/单调递增 tag 打包进指针**（`atomic.Pointer[T]` + 结构体内版本字段）来规避。
- **Go 1.19 内存模型修订**：`sync/atomic` 全部操作定义为**顺序一致**，可以放心用原子操作在 goroutine 间传递「某个值」，但**不要**用它顺带保证其它普通变量的可见性（见 Q14）。
- **建议**：先用锁保证正确，压测证明锁是瓶颈后再换原子或无锁结构，并保留 benchmark 证据（Q27）。

**⚠️ 常见误区**：① 把「多字段一起更新」硬用两个原子操作拼（中间态可被观察到）；② 无锁 = 一定更快（高竞争下 CAS 自旋反而烧 CPU，可能不如锁）；③ ABA 不处理直接上生产。

**📝 一句话总结**：单个变量用原子，一段逻辑用锁；无锁靠 CAS 循环 + 版本号防 ABA；先用锁写对，再用数据证明可以优化。

---

### Q5: Mutex 几种状态

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：正常模式、饥饿模式、自旋状态、等待状态。

**💡 记忆关键词**：locked/woken/starved、正常饥饿、自旋等待、状态位

**答案要点**：
- 状态位：`locked`、`woken`、`starved`。
- 正常模式：新 goroutine 可与等待者竞争。
- 饥饿模式：直接传递给队列头部等待者。
- 自旋：短暂忙等待，避免立即挂起。

```go
const (
    mutexLocked      = 1 << iota
    mutexWoken
    mutexStarving
    mutexWaiterShift = iota
)
```

---

### Q6: Mutex 正常模式和饥饿模式

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：模式切换、阈值、公平性。

**💡 记忆关键词**：正常插队、饥饿FIFO、1ms阈值、Go1.9引入

**答案要点**：
- **正常模式**：等待者排队，新 goroutine 可插队（不公平但吞吐高）。
- **饥饿模式**：等待超过 1ms 触发，新 goroutine 不竞争，直接排队。
- **切换**：饥饿模式下等待者获得锁后，若等待时间 < 1ms 或队列尾部，切回正常模式。
- Go 1.9 引入饥饿模式解决尾部延迟问题。

```mermaid
stateDiagram-v2
    [*] --> 正常模式 : 初始状态
    正常模式 --> 饥饿模式 : 等待者阻塞 > 1ms
    饥饿模式 --> 正常模式 : 等待者等待时间 < 1ms 或队列尾部
    饥饿模式 --> 饥饿模式 : 继续饥饿模式传递
    正常模式 --> 正常模式 : 新 goroutine 竞争成功

    note right of 正常模式
        新 goroutine 可插队
        高吞吐，低公平
    end note

    note right of 饥饿模式
        FIFO 队列传递
        低延迟，高公平
    end note
```

---

### Q7: Mutex 允许自旋的条件

**难度**：⭐⭐⭐ | **频率**：📖 了解

**考点**：自旋策略、多核、运行时判断。

**💡 记忆关键词**：多核GOMAXPROCS、队列非空、4次限制、忙等待

**答案要点**：
- 多核处理器（GOMAXPROCS > 1）。
- 全局运行队列非空或有空闲 P。
- 当前 P 的本地队列非空。
- 自旋次数有限（通常 4 次），避免 CPU 浪费。

```go
func runtime_canSpin(i int) bool {
    if i >= active_spin {
        return false
    }
    if ncpu <= 1 {
        return false
    }
    if gomaxprocs <= 1 || gp.schedlink != 0 {
        return false
    }
    return true
}
```

---

### Q8: RWMutex 实现

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：读写分离、计数器、写优先。

**💡 记忆关键词**：readerCount、写优先、阻塞新读者、Go1.14+

**答案要点**：
- 内部维护 `readerCount`（读计数）和 writer 锁。
- 读锁：`readerCount++`，若无写者则直接获取。
- 写锁：阻塞新读者，等待现有读者完成。
- Go 1.14+：写者优先，防止写饥饿。

```go
type RWMutex struct {
    w           Mutex
    writerSem   uint32
    readerSem   uint32
    readerCount int32
    readerWait  int32
}

func (rw *RWMutex) RLock() {
    if atomic.AddInt32(&rw.readerCount, 1) < 0 {
        runtime_SemacquireMutex(&rw.readerSem, false, 0)
    }
}

func (rw *RWMutex) Lock() {
    rw.w.Lock()
    r := atomic.AddInt32(&rw.readerCount, -rwmutexMaxReaders)
    if r != 0 {
        rw.readerWait = r
        runtime_SemacquireMutex(&rw.writerSem, false, 0)
    }
}
```

---

### Q9: RWMutex 注意事项

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：不可重入、升级死锁、降级问题。

**💡 记忆关键词**：不可重入、读升写死锁、写降读安全、读多写少

**答案要点**：
- 不可重入：同一 goroutine 不能重复获取同一把锁。
- 读锁不能升级为写锁（会导致死锁）。
- 写锁可降级为读锁（先 `Unlock()` 再 `RLock()`）。
- 不适合读多写少且读操作耗时的场景。

```go
var rw sync.RWMutex
func deadlock() {
    rw.RLock()
    rw.Lock()
    rw.Unlock()
    rw.RUnlock()
}

func correct() {
    rw.RLock()
    data := readData()
    rw.RUnlock()

    if needUpdate(data) {
        rw.Lock()
        writeData(data)
        rw.Unlock()
    }
}
```

---

### Q10: Cond 是什么

**难度**：⭐⭐ | **频率**：📖 了解

**考点**：条件变量、等待/通知、sync.Cond。

**💡 记忆关键词**：条件变量、Wait释放锁、Signal唤醒一、Broadcast唤醒全

**答案要点**：
- 条件变量：让 goroutine 等待某个条件成立。
- `sync.Cond` 基于 Locker（Mutex 或 RWMutex）。
- `Wait()`：释放锁并阻塞，被唤醒后重新获取锁。
- `Signal()`：唤醒一个等待者。
- `Broadcast()`：唤醒所有等待者。

```go
type Cond struct {
    noCopy noCopy
    L      Locker
    notify notifyList
    checker copyChecker
}

var mu sync.Mutex
cond := sync.NewCond(&mu)
var ready bool

go func() {
    cond.L.Lock()
    for !ready {
        cond.Wait()
    }
    fmt.Println("条件满足！")
    cond.L.Unlock()
}()

mu.Lock()
ready = true
cond.Signal()
mu.Unlock()
```

---

### Q11: Broadcast 和 Signal 区别

**难度**：⭐⭐ | **频率**：📖 了解

**考点**：单播 vs 广播、惊群效应、性能。

**💡 记忆关键词**：Signal单播、Broadcast广播、惊群效应、配置变更

**答案要点**：
- `Signal()`：唤醒一个等待者（FIFO 队列头部）。
- `Broadcast()`：唤醒所有等待者。
- Broadcast 可能导致惊群效应，需谨慎使用。
- 适用场景：Signal 用于一对一通知，Broadcast 用于配置变更等全局事件。

```go
cond.Signal()
cond.Broadcast()
```

---

### Q12: Cond 中 Wait 使用

**难度**：⭐⭐ | **频率**：📖 了解

**考点**：循环检查、虚假唤醒、锁保护。

**💡 记忆关键词**：for循环检查、虚假唤醒、Wait释放重获、if错误

**答案要点**：
- Wait 必须在循环中使用（检查条件）。
- 可能被虚假唤醒（spurious wakeup）。
- Wait 自动释放锁，唤醒后重新获取。

```go
cond.L.Lock()
for !condition() {
    cond.Wait()
}
cond.L.Unlock()
```

---

### Q13: WaitGroup 用法

**难度**：⭐⭐ | **频率**：🔥 高频

**考点**：Add/Done/Wait、goroutine 同步、计数器。

**💡 记忆关键词**：Add前Done后、Wait阻塞、计数器归零、传指针

**答案要点**：
- `Add(n)`：增加计数器。
- `Done()`：计数器减一（等价于 Add(-1)）。
- `Wait()`：阻塞直到计数器为零。
- 注意：Add 必须在 goroutine 启动前调用。

```go
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        fmt.Println("task", id, "done")
    }(i)
}
wg.Wait()
fmt.Println("all tasks completed")
```

---

### Q14: WaitGroup 实现原理

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：原子操作、信号量、状态位。

**💡 记忆关键词**：64位状态、高32计数器、低32等待者、信号量阻塞

**答案要点**：
- 内部使用 64 位状态：高 32 位计数器，低 32 位等待者数。
- 使用原子操作（atomic）更新计数器。
- Wait 时若计数器非零，使用信号量阻塞。
- Done 时若计数器归零，释放所有等待者。
- 不可复制使用（需传指针）。

```go
func (wg *WaitGroup) Add(delta int) {
    state := atomic.AddUint64(&wg.state, uint64(delta)<<32)
    v := int32(state >> 32)
    w := uint32(state)

    if v < 0 {
        panic("negative counter")
    }
    if v == 0 && w > 0 {
        runtime_Semrelease(&wg.sema, false, 0)
    }
}
```

---

### Q15: 什么是 sync.Once

**难度**：⭐⭐ | **频率**：🔥 高频

**考点**：单次执行、线程安全、懒加载。

**💡 记忆关键词**：只执行一次、Mutex+atomic、懒加载单例、panic可重试

**答案要点**：
- 保证函数只执行一次，即使多次调用。
- 内部使用 Mutex + atomic 实现（`done uint32` 标志 + `doSlow`）。
- 适合懒加载单例、初始化配置。
- **panic 语义（易混淆）**：`doSlow` 里 `defer atomic.StoreUint32(&o.done, 1)` 先于 `f()` 注册，所以 **f panic 后 `done` 仍会被置 1，后续 `Do` 不会再执行**（不会「重试」）。若需要「失败可重试」，要用自己的错误记录 + `sync.Mutex` 或 `singleflight` 包装。

```go
type Once struct {
    done uint32
    m    Mutex
}

var once sync.Once
var config *Config

func GetConfig() *Config {
    once.Do(func() {
        config = loadConfig()
    })
    return config
}
```

---

### Q16: 什么操作叫做原子操作

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：不可分割、CAS、硬件指令。

**💡 记忆关键词**：不可中断、sync/atomic、CPU指令、Add/Load/Store/CAS

**答案要点**：
- 原子操作是不可中断的操作，要么全部完成，要么完全不执行。
- Go 中通过 `sync/atomic` 包提供。
- 底层依赖 CPU 的原子指令（如 x86 的 LOCK 前缀、CMPXCHG）。
- 常见操作：Add、Load、Store、Swap、CompareAndSwap。

```go
import "sync/atomic"

var counter int64
atomic.AddInt64(&counter, 1)
val := atomic.LoadInt64(&counter)
atomic.StoreInt64(&counter, 100)
old := atomic.SwapInt64(&counter, 200)

var ptr atomic.Pointer[Config]
ptr.Store(&Config{})
cfg := ptr.Load()
```

---

### Q17: 原子操作和锁的区别

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：性能、适用场景、粒度。

**💡 记忆关键词**：硬件级vs软件级、单变量vs多变量、无锁vs有锁、性能对比

**答案要点**：
- 原子操作：硬件级支持，无锁，性能极高，适合简单变量。
- 锁：软件级实现，可保护复杂临界区，开销较大。
- 原子操作无法保护多变量一致性。
- 选择原则：单变量用原子操作，多变量/复杂逻辑用锁。

```go
var hits atomic.Int64
hits.Add(1)

var mu sync.Mutex
var cache map[string]string
func updateCache(k, v string) {
    mu.Lock()
    cache[k] = v
    mu.Unlock()
}
```

---

### Q18: 什么是 CAS

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：Compare And Swap、无锁编程、ABA 问题。

**💡 记忆关键词**：比较并交换、无锁基础、ABA问题、版本号解决

**答案要点**：
- CAS：比较并交换，原子地检查值是否为预期，若是则更新。
- `atomic.CompareAndSwapInt64(&val, old, new)`。
- 无锁编程的基础。
- ABA 问题：值从 A→B→A，CAS 无法察觉，可用版本号解决。
- Go 1.19+ 引入 atomic 泛型类型。

```go
var value int64 = 10

if atomic.CompareAndSwapInt64(&value, 10, 20) {
    fmt.Println("更新成功")
} else {
    fmt.Println("值已被其他 goroutine 修改")
}

type Node struct {
    Value int
    Next  *Node
}

var head atomic.Pointer[Node]

func Push(v int) {
    newHead := &Node{Value: v}
    for {
        oldHead := head.Load()
        newHead.Next = oldHead
        if head.CompareAndSwap(oldHead, newHead) {
            break
        }
    }
}
```

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优

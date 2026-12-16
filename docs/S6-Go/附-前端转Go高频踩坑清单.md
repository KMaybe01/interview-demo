# 附 · 前端转 Go 高频踩坑清单（20 例）

> **定位**：把分散在六篇里的「前端直觉 vs Go 现实」矛盾点收拢成一份**避坑速查**。适合转 Go 的第一周通读一遍，写代码时对照自查。
> **适用读者**：有前端（JS/TS）经验、刚开始写 Go 的人 ｜ 每一条都标注**对应专题**，方便回查原理。
> **用法**：每条 = `坑` → `为什么你会这么写（前端直觉）` → `正确写法` → `对应章节`。

---

## ⚠️ 阅读约定

Go 的很多「坑」本质是**运行模型不同**：JS 是单线程事件循环 + 引用语义 + try/catch，Go 是**多 goroutine + 值语义 + error 返回值**。下面 20 条就是这两套模型正面碰撞时最容易栽的地方。

---

## 一、类型与零值（最容易导致运行时 panic）

### 1. nil map 直接写 → panic
- **坑**：`var m map[string]int; m["a"] = 1` 直接 `panic: assignment to entry in nil map`。
- **前端直觉**：JS 里 `const m = {}; m.a = 1` 永远没事，对象随时可加属性。
- **正确写法**：map 是**引用类型但零值是 nil**，必须先 `make` 或字面量：`m := make(map[string]int)` 或 `m := map[string]int{}`。
- **对应章节**：[1-01 变量常量类型与运算符](./1-01-变量常量类型与运算符.md)

### 2. slice 的 append 可能共享底层数组 → 子切片污染原数组
- **坑**：`a := []int{1,2,3}; b := a[:2]; b[0] = 99` 后 `a[0]` 也变成 99。
- **前端直觉**：JS 里 `array.slice()` 返回**深拷贝语义的独立数组**（其实是浅拷贝但基本类型不受影响），改子数组不影响原数组。
- **正确写法**：需要独立副本时 `b := append([]int(nil), a[:2]...)` 或 `copy`；或理解「slice 是 ptr/len/cap 描述符，append 可能复用底层数组」。
- **对应章节**：[1-01 变量常量类型与运算符](./1-01-变量常量类型与运算符.md)

### 3. 结构体是值类型，函数传参是拷贝 → 改了没生效
- **坑**：`func f(o Order) { o.Status = "X" }` 调用后原 `Order` 没变。
- **前端直觉**：JS 对象/数组默认是**引用传递**，函数里改属性外面跟着变。
- **正确写法**：要修改传 `*Order` 指针，或返回新值由调用方接收。Go 的「值语义」才是默认。
- **对应章节**：[1-01 变量常量类型与运算符](./1-01-变量常量类型与运算符.md)、[1-03 结构体方法与接口](./1-03-结构体方法与接口.md)

### 4. rune vs byte 混淆 → 中文按字节截断乱码
- **坑**：`s := "你好"; s[0]` 拿到的是**字节**不是字符，按 byte 截字符串会把中文切坏。
- **前端直觉**：JS `string[index]` 是 UTF-16 码元，中文基本能按「字符」取到（虽也不完全准，但比 Go 字节安全）。
- **正确写法**：遍历/处理中文用 `for range s`（按 rune）或转 `[]rune(s)`；长度用 `utf8.RuneCountInString`。
- **对应章节**：[1-01 变量常量类型与运算符](./1-01-变量常量类型与运算符.md)

### 5. 接口的零值是 nil，但「含 nil 指针的接口 ≠ nil」
- **坑**：`var e error = (*MyErr)(nil); if e != nil` 结果是 **true**——接口底层有类型信息就非 nil。
- **前端直觉**：JS 里 `null` 就是 `null`，没有「带类型的 null」。
- **正确写法**：返回错误时直接 `return nil` 而非 `return (*MyErr)(nil)`；判空用 `errors.Is` 而非类型比较。
- **对应章节**：[1-03 结构体方法与接口](./1-03-结构体方法与接口.md)

---

## 二、错误处理（最大的思维切换）

### 6. 把 error 当异常用 / 到处 panic
- **坑**：遇到错误就 `panic`，或只在最外层 `recover`。
- **前端直觉**：JS 用 `try/catch` 包一层，错误自动往上冒。
- **正确写法**：error 是**普通返回值**，显式 `if err != nil { return fmt.Errorf("...: %w", err) }` 层层包装上抛；`panic` 只用于「不可恢复的程序错误」。
- **对应章节**：[1-03 结构体方法与接口](./1-03-结构体方法与接口.md)、[7-37 项目规范与代码审查](./7-37-项目规范与代码审查.md)

### 7. 吞错：`_ = err` 或只 log 不返回
- **坑**：`if err != nil { log.Println(err); return }` 把错误「打印了但没处理」，调用方以为成功了。
- **前端直觉**：JS 里 `await` 失败常在 `.catch` 里 `console.log` 就当处理了。
- **正确写法**：要么处理（重试/兜底/返回给调用方），要么 `return err` 上抛；**绝不允许「只 log 不返回」**。
- **对应章节**：[1-03 结构体方法与接口](./1-03-结构体方法与接口.md)、[7-37 Q5](./7-37-项目规范与代码审查.md)

### 8. 用 `strings.Contains(err.Error(), "xxx")` 判断错误类型
- **坑**：靠错误字符串判断分支，文案一改逻辑就崩。
- **前端直觉**：JS 里 `if (e.message.includes('timeout'))` 是常见写法（因为没有更好的类型判别）。
- **正确写法**：定义哨兵错误 `var ErrTimeout = errors.New("timeout")`，用 `errors.Is(err, ErrTimeout)`；需要取字段用 `errors.As(err, &target)`（Go 1.26+ 有泛型 `errors.AsType[T]`）。
- **对应章节**：[1-03 结构体方法与接口](./1-03-结构体方法与接口.md)、[7-37 Q5](./7-37-项目规范与代码审查.md)

---

## 三、并发（Go 的杀手锏，也是最大的坑）

### 9. goroutine 泄漏：发了没人收 / 忘记 `cancel()`
- **坑**：`ch <- v` 但没有接收者，或 `context.WithCancel` 后忘了 `defer cancel()`，goroutine 永久阻塞，数量单调上涨拖垮 GC。
- **前端直觉**：JS Promise 没人 await 最多占点内存，事件循环不会「卡死一个协程」。
- **正确写法**：每个 goroutine 必须有**明确的退出路径**；用 `context` 统一取消；单测里断言 `runtime.NumGoroutine()` 不增长。
- **对应章节**：[2-05 goroutine、channel 与 select](./2-05-goroutine-channel与select.md)（Q20 泄漏排查）、[2-07 Q12/Q13 context](./2-05-goroutine-channel与select.md)

### 10. 向已关闭 channel 发送 / 重复关闭 → panic
- **坑**：channel 关了再 `ch <- 1` 直接 panic；关两次也 panic。
- **前端直觉**：JS 没有这种原语，没有「向已关闭队列发消息会炸」的概念。
- **正确写法**：**由发送方负责关闭**；消费端用 `for v := range ch` 或 `v, ok := <-ch` 判断关闭；需要广播退出用 `close(done)`。
- **对应章节**：[2-05 goroutine、channel 与 select](./2-05-goroutine-channel与select.md)（Q5 channel 五大陷阱）

### 11. `sync.Mutex` 不可重入 → 同一 goroutine 重复 Lock 死锁
- **坑**：函数 A 持锁调用函数 B，B 也要同一把锁 → 自己等自己，死锁。
- **前端直觉**：JS 单线程没有锁，根本不会有「重入锁」的概念。
- **正确写法**：拆解锁范围避免嵌套；必须嵌套时用 `TryLock` + 超时回退；或用 `RWMutex` 区分读写。
- **对应章节**：[2-05 goroutine、channel 与 select](./2-05-goroutine-channel与select.md)（Q7 mutex / Q17 死锁）

### 12. 在 goroutine 里 panic 没人 recover → 整个进程崩
- **坑**：`go func(){ panic("x") }()` 没有 `recover`，会终止整个进程。
- **前端直觉**：JS 里未捕获的 Promise 异常只会在控制台报错，不会杀掉页面。
- **正确写法**：子 goroutine 内 `defer func(){ if r := recover(); r != nil { ... } }()` 把 panic 转成 error；框架层统一 recover。
- **对应章节**：[1-03 结构体方法与接口](./1-03-结构体方法与接口.md)（Q7 panic/recover）、[2-05 Q3 goroutine 退出](./2-05-goroutine-channel与select.md)

---

## 四、工程与分层

### 13. 随意使用全局可变状态
- **坑**：包级 `var db *sql.DB` 到处改，并发下出数据竞争，且难测试。
- **前端直觉**：JS module 级变量随便用，反正单线程。
- **正确写法**：用**依赖注入**把配置/客户端传进来；只有「真的不被并发改写」的（如全局 logger、带池的 `http.Client`）才做单例。
- **对应章节**：[7-37 项目规范与代码审查](./7-37-项目规范与代码审查.md)（Q1 反模式）

### 14. 为每个 struct 都配一个 interface
- **坑**：`type UserService interface { ... }` 对应一个 `userService` 实现，纯噪音。
- **前端直觉**：TS 里随手写 `interface` 描述形状，很自然。
- **正确写法**：Go 接口**小而专（1~3 个方法）**、**由使用方定义**；只在「要 mock / 多实现 / 解耦」时才抽象。
- **对应章节**：[1-04 错误处理、泛型与包管理](./1-04-错误处理泛型与包管理.md)、[7-37 Q7](./7-37-项目规范与代码审查.md)

### 15. 分层混乱：handler 里写 SQL、service 里 `c.JSON`
- **坑**：业务写进 handler，HTTP 框架写进 service，换协议/加 MQ 消费者就没法复用。
- **前端直觉**：前端常把请求和组件写在一起，是同一个「错误分层」的翻版。
- **正确写法**：`handler`（协议转换）→ `service`（业务+事务）→ `repository`（数据），**依赖单向向内**；接口由使用方定义。
- **对应章节**：[7-37 项目规范与代码审查](./7-37-项目规范与代码审查.md)（Q4 分层）、[4-14 net/http 与 RESTful API 设计](./4-14-net-http与RESTful-API设计.md)

---

## 五、方法与接口细节

### 16. 值接收者 vs 指针接收者搞混 → 方法里改字段不生效
- **坑**：`func (o Order) SetStatus(s) { o.Status = s }` 调用后原对象没变。
- **前端直觉**：JS class 方法永远改 `this`，没有「值拷贝接收者」的概念。
- **正确写法**：要改状态用 `(o *Order)` 指针接收者；大结构体避免拷贝也用指针接收者。
- **对应章节**：[1-03 结构体方法与接口](./1-03-结构体方法与接口.md)（Q8 方法）

### 17. 循环变量被 goroutine 闭包捕获（Go 1.22 前经典坑）
- **坑**：`for i:=0;i<n;i++ { go func(){ fmt.Println(i) }() }` 打印的全是 `n`（Go 1.22 前）。
- **前端直觉**：JS `let`/`const` 块级作用域，每次循环是新绑定，没有这坑。
- **正确写法**：Go 1.22+ 已修复（每轮循环独立变量）；旧版本把 `i` 作为参数传进闭包 `go func(i int){...}(i)`。
- **对应章节**：[1-01 变量常量类型与运算符](./1-01-变量常量类型与运算符.md)、[2-05 goroutine、channel 与 select](./2-05-goroutine-channel与select.md)

---

## 六、序列化与工具链

### 18. JSON 字段名大小写对不上
- **坑**：`Amount int64` 默认序列化成 `"Amount"`，前端 axios 期望 `"amount"` → 字段取不到。
- **前端直觉**：JS 对象 key 原样输出，没有「导出字段名转换」。
- **正确写法**：显式 `json:"amount"` tag；注意 `omitempty`、`string` 等选项（见 [8-41 §14 错误契约](./8-41-Go与前端交互及AI工程化.md)）。
- **对应章节**：[1-04 错误处理、泛型与包管理](./1-04-错误处理泛型与包管理.md)、[8-41 Go 与前端交互及 AI 工程化](./8-41-Go与前端交互及AI工程化.md)

### 19. defer 执行顺序与闭包捕获理解错
- **坑**：以为 defer 一定在函数「真正 return 前」按书写顺序执行，或在 defer 闭包里读到意外的变量值。
- **前端直觉**：JS 没有 defer，finally 语义简单。
- **正确写法**：defer 是**栈（LIFO）**，且捕获的是「定义时」的变量值（命名返回值除外）；`defer mu.Unlock()` 要在 `mu.Lock()` 之后。
- **对应章节**：[1-01 变量常量类型与运算符](./1-01-变量常量类型与运算符.md)、[3-12 核心数据结构底层](./3-12-核心数据结构底层.md)

### 20. 直接改 `go.mod` 不 `go mod tidy` / 提交本地 `replace`
- **坑**：手动改依赖后编译能过，但 `go.mod`/`go.sum` 不一致；或把 `replace => ../local` 提交到主干，CI 全红。
- **前端直觉**：JS `npm install` 自动改 `package.json`，没有「手动维护 lock + 禁止本地路径」的概念。
- **正确写法**：依赖变更后跑 `go mod tidy`；**禁止把本地 replace 提交主干**；定期 `go list -m -u all` 升级 + `govulncheck` 查漏洞。
- **对应章节**：[7-37 项目规范与代码审查](./7-37-项目规范与代码审查.md)（Q7 依赖管理）、[7-34 CI/CD 与 DevOps](./7-34-CICD与DevOps.md)

---

## ✅ 自查清单

- [ ] 写 map 前先问自己「它 make 了吗」
- [ ] 看到 `if err != nil` 就停一下：是「处理」还是「上抛」还是「吞了」
- [ ] 起 goroutine 前问：它有退出路径吗？context 取消了吗？
- [ ] 改结构体字段的方法，接收者是 `*T` 吗？
- [ ] 提交前 `go vet ./...` + `go mod tidy` 过一遍

> 💡 这 20 条是「前端转 Go 第一周」的最高频雷区。把对应章节通读一遍，比背 100 道八股题更能让你写出**不踩雷的 Go 代码**。

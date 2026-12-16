# 篇七 · 工程效能、设计模式与生态 · 31 测试体系：表驱动 / testify / ginkgo / gomock

> **定位**：从 `go test` 原生能力到 testify / gomock / gomonkey / ginkgo 工具链，构建可信、可维护、不 flaky 的 Go 测试体系
> **面试权重**：🔥🔥🔥🔥 高频 ｜ **前置**：1-04
> **🔁 前端类比**：Go 的 `testing` 包 ≈ Vitest/Jest 内核（用例 + 断言 + mock）；表驱动 ≈ `test.each`；`gomock` ≈ `jest.fn`/`vi.fn`；`httptest` ≈ MSW + Supertest。

## 🧭 核心考点

- 测试三分类（单元 / 集成 / 端到端）与文件命名、`TestXxx(t *testing.T)` 签名规则
- 表驱动测试：`t.Run` 子测试、`t.Parallel` 并行、Go 1.22 前循环变量捕获陷阱
- testify：`assert` 与 `require` 的差异、`suite` 的 Setup/TearDown 生命周期
- gomock：代码生成、`EXPECT` 期望、`gomock.Any()` / `InAnyOrder` / `Times`
- gomonkey 函数打桩与内联陷阱（`-gcflags=all=-l`）
- `go test` 常用 flag：`-run` / `-count` / `-race` / `-cover` / `-v` / `-short`
- 覆盖率与 `-coverprofile` 的正确看待，拒绝唯覆盖率论
- benchmark：`testing.B`、`b.ReportAllocs()`、`benchstat` 对比
- fuzz 模糊测试：`FuzzXxx(f *testing.F)`（Go 1.18+）与语料库
- `testing/synctest`（Go 1.24+）：确定性并发测试，替代 flaky 的 `time.Sleep`
- `httptest`：无真实端口的 HTTP 集成测试
- 测试分层金字塔与测试替身选型（fake / stub / mock / spy）
- flaky 测试成因与治理、TDD 在 Go 中的实践边界

## 📑 本篇题目索引（共 14 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | Go 测试如何分类？文件命名与函数签名有哪些硬性规则？ | ⭐⭐ | 📌 常考 |
| Q2 | 什么是表驱动测试？`t.Run` 与 `t.Parallel` 有哪些坑？ | ⭐⭐⭐ | 🔥 高频 |
| Q3 | testify 中 `assert` 与 `require` 有什么区别？`suite` 解决什么问题？ | ⭐⭐⭐ | 🔥 高频 |
| Q4 | gomock 如何生成与使用 mock？`gomock.Any()` / `InAnyOrder` 怎么用？ | ⭐⭐⭐ | 🔥 高频 |
| Q5 | gomonkey 如何给函数打桩？为什么必须关闭内联？ | ⭐⭐⭐ | 📌 常考 |
| Q6 | `go test` 常用 flag 有哪些？`-race` 与 `-count` 在什么场景必用？ | ⭐⭐ | 🔥 高频 |
| Q7 | 如何看待测试覆盖率？`-coverprofile` 的正确用法是什么？ | ⭐⭐⭐ | 📌 常考 |
| Q8 | Go benchmark 怎么写？`b.ReportAllocs()` 与 `benchstat` 怎么用？ | ⭐⭐⭐ | 📌 常考 |
| Q9 | Go 的 fuzz 模糊测试是什么？和单元测试有何不同？ | ⭐⭐⭐ | 📖 了解 |
| Q10 | `testing/synctest` 如何解决并发测试的不确定性？ | ⭐⭐⭐ | 📌 常考 |
| Q11 | 如何用 `httptest` 做 HTTP 集成测试？ | ⭐⭐⭐ | 🔥 高频 |
| Q12 | 测试分层金字塔是什么？fake / stub / mock / spy 如何选型？ | ⭐⭐⭐ | 🔥 高频 |
| Q13 | flaky 测试（不稳定测试）的成因有哪些？如何治理？ | ⭐⭐⭐ | 📌 常考 |
| Q14 | 谈谈 TDD 在 Go 项目中的实践边界。 | ⭐⭐ | 📖 了解 |

---

### Q1: Go 测试如何分类？文件命名与函数签名有哪些硬性规则？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：`_test.go`、测试三分类、`TestXxx(t *testing.T)`、`ExampleXxx`、`go test` 发现机制。

**💡 记忆关键词**：`_test.go`、`Test` 前缀大写、`*testing.T`、单元/集成/端到端、同包与外部包

**答案要点**：
- **结论**：Go 用「约定优于配置」——凡是 `xxx_test.go` 文件、且函数签名形如 `func TestXxx(t *testing.T)` 的，才会被 `go test` 自动发现执行。`Xxx` 必须**大写开头**（Go 1. 之后紧跟的字母若小写则不被识别，惯例是 PascalCase）。
- **测试三分类**：

| 分类 | 粒度 | 依赖 | 典型靶子（本仓库） | 特点 |
|------|------|------|--------------------|------|
| 单元测试 | 函数 / 方法 | 全 mock，无 I/O | `internal/payment/handler_test.go` 状态机转移 | 快、确定、数量最多 |
| 集成测试 | 多组件协作 | 真实 DB/HTTP（可控环境） | `internal/auth/service_test.go` + `httptest` | 验证接缝，稍慢 |
| 端到端测试 | 全链路 | 真实服务/浏览器 | 前端 Playwright / 后端起服务跑 API | 最慢、最贵、最少 |

- **三类函数签名**：`TestXxx(t *testing.T)`（测试）、`BenchmarkXxx(b *testing.B)`（基准）、`FuzzXxx(f *testing.F)`（模糊，Go 1.18+）、`ExampleXxx()`（示例，可执行且校验输出注释）。
- **包选择**：`package foo`（同包，可测未导出函数，本仓库 `auth/service_test.go` 即同包）与 `package foo_test`（外部包，只测导出 API，更黑盒）。
- **`t.Helper()`**：标记辅助函数，报错时定位到调用行而非辅助函数内部——本仓库 `newTestAuth`、`readBody` 都用了它。

**⚠️ 常见误区**：① 测试文件忘了 `_test.go` 后缀导致根本没跑；② 辅助函数不加 `t.Helper()`，失败时行号指错；③ 把集成测试写成需要外部真实服务、CI 上必挂。

**📝 一句话总结**：`go test` 靠 `_test.go` 文件名 + `TestXxx(t *testing.T)` 签名自动发现；按单元/集成/端到端分层，配合 `t.Helper()` 让失败定位精准。

---

### Q2: 什么是表驱动测试？`t.Run` 与 `t.Parallel` 有哪些坑？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：table-driven、子测试、`t.Parallel`、闭包变量捕获（Go 1.22 语义变化）。

**💡 记忆关键词**：测试用例表、`t.Run` 子测试、`t.Parallel`、循环变量捕获、`tc := tc`

**答案要点**：
- **结论**：表驱动测试是把多组「输入 + 期望」放进一个 slice 表，循环用 `t.Run` 生成子测试，**一份逻辑覆盖所有边界**，是 Go 社区最推崇的写法（标准库大量使用）。
- **范式骨架**：

```go
func TestTransfer(t *testing.T) {
    tests := []struct {
        name    string
        from, to int
        amount  int
        wantErr bool
    }{
        {"正常转账", 100, 0, 30, false},
        {"余额不足", 10, 0, 30, true},
    }
    for _, tc := range tests {
        tc := tc // Go < 1.22 必须：避免闭包捕获循环变量
        t.Run(tc.name, func(t *testing.T) {
            // t.Parallel()  // 无共享状态时可开启
            err := transfer(tc.from, tc.to, tc.amount)
            if (err != nil) != tc.wantErr {
                t.Fatalf("wantErr=%v, got %v", tc.wantErr, err)
            }
        })
    }
}
```

- **`t.Run` 价值**：独立子测试名（`-run TestTransfer/余额不足` 可单独跑）、失败隔离、可单独并行。
- **`t.Parallel()`**：标记该子测试可与其他并行子测试同时跑，缩短总时长；**前提是无共享可变状态**（共享 DB、全局时间、全局 mock 都会互相污染）。
- **循环变量陷阱**：Go 1.22 之前 `range` 变量是同一个复用变量，闭包捕获会拿到最后一个值，必须 `tc := tc` 遮蔽；Go 1.22+ 改为每次迭代新变量（见 7-38 Q4），但**为兼容旧 module 仍建议写 `tc := tc`**，这是「版本导致行为变化」的经典案例。

**🔁 前端类比**：表驱动测试 ≈ Vitest/Jest 的 `test.each([...])` / `it.each`，`t.Run(tc.name, ...)` 对应每个生成用例的标题；`t.Parallel()` ≈ Vitest 的 `describe.concurrent`。闭包捕获循环变量的老坑，和 JS 里 `for (var i...)` 的经典闭包问题如出一辙。

**⚠️ 常见误区**：① 开了 `t.Parallel()` 却共享全局状态导致数据竞争；② Go 1.22 后以为万事大吉删掉 `tc := tc`，旧 module 下出错；③ 把期望值写死在断言里而不进表，用例可读性差。

**📝 一句话总结**：表驱动 = 「用例表 + `t.Run` 子测试」，一份逻辑覆盖全边界；并行要无共享状态，循环变量捕获用 `tc := tc` 兜底。本仓库 `internal/payment/handler_test.go` 就是状态机表驱动靶子。

---

### Q3: testify 中 `assert` 与 `require` 有什么区别？`suite` 解决什么问题？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：testify、assert/require、suite 生命周期、依赖成熟度。

**💡 记忆关键词**：assert 继续、require 中断、`suite.Run`、SetupTest/TearDownTest、`NoError`

**答案要点**：
- **结论**：`assert` 断言失败后**只记录失败、继续执行**当前测试函数；`require` 断言失败后立即 `t.FailNow()`**中断**。取 `require` 的黄金场景是「前置条件失败则后续无意义」，如 `require.NoError(t, err)` 后再用返回值，避免 panic。
- **典型用法**：

```go
require.NoError(t, err)          // 失败即停，后面安全用 resp
assert.Equal(t, http.StatusOK, resp.StatusCode)
assert.Contains(t, body, "token")
```

- **`suite`**：把相关测试组织成结构体方法，提供 `SetupSuite`（整套一次）/ `SetupTest`（每例前）/ `TearDownTest`（每例后）等钩子，适合共享 fixture 的集成测试；入口 `suite.Run(t, new(MySuite))`。
- **成熟度与版本**：testify 是当前主线断言库，**当前主线版本 v1.12.1（2026-08-17）**；API 长期稳定，面试说「当前主线」即可。它不绑死 Go 版本，与原生 `testing` 共存。
- **取舍**：原生 `testing` 无第三方依赖、`if got != want` 直白；testify 表达力强但引入依赖。小项目/标准库风格倾向原生，业务项目 testify 更常见。

**🔁 前端类比**：`require` ≈ `expect(x).toBeDefined()` 后立即 `return`/抛错终止；`assert` ≈ 收集所有 `expect` 失败再统一报告。`suite` ≈ Jest/Vitest 的 `beforeAll`/`beforeEach`/`afterEach` + `describe` 分组。

**⚠️ 常见误区**：① 用 `assert.NoError` 后直接解引用可能为 nil 的返回值导致 panic（应改 `require`）；② 在并行测试里用 suite 共享字段导致竞争；③ 断言消息不含上下文，失败难定位。

**📝 一句话总结**：`require` 失败即停用于前置校验，`assert` 失败继续用于并列断言；`suite` 用生命周期钩子管理共享 fixture，成熟度说「当前主线」即可。

---

### Q4: gomock 如何生成与使用 mock？`gomock.Any()` / `InAnyOrder` 怎么用？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：gomock、`mockgen`、EXPECT、匹配器、顺序控制、uber-go/mock 迁移。

**💡 记忆关键词**：`mockgen` 生成、`EXPECT().Method().Return()`、`gomock.Any`、`InAnyOrder`、`Times`、`Finish`

**答案要点**：
- **结论**：gomock 基于**接口**生成 mock 实现，让你在单测里精确控制依赖行为与校验调用期望，是 Go 最主流的 mock 框架。**当前主线为 `go.uber.org/mock` v0.6.0**——原 `golang/mock` 已归档，新项目一律用 uber-go 版（迁移只需换 import 路径）。
- **流程**：
  1. 生成：`mockgen -source=repo.go -destination=mock_repo.go`（源码模式）或 `-destination` + reflect 模式；
  2. 建控制器：`ctrl := gomock.NewController(t)`（新版自动 `Finish`，不必手动 defer）；
  3. 设期望：`mock.EXPECT().Get(tc.wantKey).Return(want, nil).Times(1)`；
  4. 注入被测对象，执行并断言。
- **匹配器**：

| 写法 | 含义 | 场景 |
|------|------|------|
| `gomock.Any()` | 匹配任意实参 | 不关心具体值（如 context） |
| `gomock.Eq(x)` | 精确相等 | 默认即为精确匹配 |
| `gomock.InAnyOrder(calls...)` | 多个调用不要求顺序 | 并发/无序调用 |
| `gomock.InOrder(a, b)` | 严格顺序 | 有先后依赖的调用 |
| `.Times(n)` / `.AnyTimes()` | 调用次数 | 幂等/重试断言 |

- **适用边界**：gomock 只能 mock **接口**；想 mock 具体函数/方法需用 gomonkey（见 Q5）。过度设 `EXPECT` 会把测试绑死实现细节（「过度指定」），应只校验真正关键的交互。

**🔁 前端类比**：`EXPECT().Get(key).Return(v)` ≈ `jest.fn().mockReturnValue(v)`；`gomock.Any()` ≈ `expect.anything()`；`InAnyOrder` ≈ `toHaveBeenCalledWith` 不校验调用顺序；`mockgen` 生成代码 ≈ TS 里用 `vitest-mock-extended` 为接口生成 mock。

**⚠️ 常见误区**：① 把 gomock 用在具体类型上（编译不过，应先抽接口）；② 设了期望却因分支没走到而 `Finish` 报错（用 `AnyTimes()` 或修正用例）；③ 对无关参数也精确匹配，重构参数即挂，测试脆弱。

**📝 一句话总结**：gomock 靠接口生成 mock，`EXPECT` 描述期望，`Any`/`InAnyOrder` 放松匹配；当前主线用 `go.uber.org/mock`，别再引已归档的 `golang/mock`。

---

### Q5: gomonkey 如何给函数打桩？为什么必须关闭内联？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：gomonkey、函数/方法打桩、内联优化、`-gcflags=all=-l`、非线程安全。

**💡 记忆关键词**：`ApplyFunc`、`ApplyMethod`、`Patches.Reset`、`-gcflags=all=-l`、补丁函数

**答案要点**：
- **结论**：gomonkey 直接**改写函数机器码入口**实现打桩，可 mock 普通函数、方法、全局变量，弥补 gomock 只能 mock 接口的不足。
- **典型用法**：

```go
patches := gomonkey.ApplyFunc(time.Now, func() time.Time { return fixedTime })
defer patches.Reset()
```

- **内联陷阱（高频追问）**：Go 编译器会把短小函数**内联**到调用方，被内联后函数入口不再是真实调用，`gomonkey` 改的入口根本不会被走到，桩**静默失效**。必须关闭内联运行测试：`go test -gcflags=all=-l ./...`。表述写「当前主线用法需关内联」即可，不必虚构补丁号。
- **其他注意**：① 打桩是**进程级、非线程安全**，不可与 `t.Parallel()` 混用；② 优先用依赖注入（把 `time.Now` 作为函数字段注入）从设计上避免打桩；③ 生产二进制不要引入 gomonkey。
- **成熟度表述**：gomonkey 是社区常用打桩库，说「当前主线用法」+「需 `-gcflags=all=-l`」即可，不要编造具体版本补丁号。

**⚠️ 常见误区**：① 忘了关内联以为库坏了（最常见）；② 并行测试里打全局桩导致互相覆盖；③ 能用接口注入却偏用 monkey patch，测试脆弱且不可移植。

**📝 一句话总结**：gomonkey 靠改机器码给函数/方法打桩，能补 gomock 不能 mock 具体函数的短板；但必须 `-gcflags=all=-l` 关内联，且不可与并行测试混用，能用 DI 就更别打桩。

---

### Q6: `go test` 常用 flag 有哪些？`-race` 与 `-count` 在什么场景必用？

**难度**：⭐⭐ | **频率**：🔥 高频

**考点**：`-run`、`-count`、`-race`、`-cover`、`-v`、`-short`、`-timeout`。

**💡 记忆关键词**：`-run` 正则过滤、`-count=1` 禁缓存、`-race` 竞态、`-cover`、`-short`

**答案要点**：
- **结论**：`go test` 的 flag 决定「跑哪些、跑几次、跑出什么信息」，CI 与本地组合不同。

| flag | 作用 | 典型场景 |
|------|------|----------|
| `-run <regex>` | 按名字正则过滤（支持 `/` 子测试） | 单跑 `-run 'TestTransfer/余额不足'` |
| `-count=n` | 重复 n 次；**`-count=1` 禁用结果缓存** | 查 flaky、基准对照 |
| `-race` | 开启数据竞争检测（TSan） | 并发包/PR/CI 必开 |
| `-cover` / `-coverprofile` | 覆盖率统计 / 输出文件 | 质量门禁 |
| `-v` | 显示每个子测试日志 | 调试失败用例 |
| `-short` | 跳过 `testing.Short()` 的重用例 | 快速本地反馈 |
| `-timeout=d` | 整体超时（默认 10m） | 防死循环挂死 CI |

- **`-count=1` 必用**：Go 会缓存「输入未变」的测试结果显示 `(cached)`，查间歇性失败时必须 `-count=1` 强制重跑。
- **`-race` 必用**：只要代码有 goroutine / 共享状态，并发 bug 靠普通测试抓不到，CI 应固定跑 `go test -race ./...`（会显著变慢、需 cgo）。
- **本仓库落地**：`.github/workflows/lint.yml` 中 `go test` 与 `go vet` 是 CI 硬门禁。

**⚠️ 常见误区**：① 以为测试「通过」就无并发问题，从不加 `-race`；② 查 flaky 时没加 `-count=1`，看到 `(cached)` 白跑；③ `-run` 正则写错导致 0 用例也显示通过（`ok ... [no tests to run]`）。

**📝 一句话总结**：`-run` 筛用例、`-count=1` 破缓存、`-race` 抓竞态、`-cover` 看覆盖；CI 固定 `go test -race ./...`，查 flaky 加 `-count=1`。

---

### Q7: 如何看待测试覆盖率？`-coverprofile` 的正确用法是什么？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：覆盖率类型、`-coverprofile`、`go tool cover`、唯覆盖率论、变异测试。

**💡 记忆关键词**：语句覆盖、`coverprofile`、HTML 报告、非银弹、关键路径优先

**答案要点**：
- **结论**：覆盖率衡量「**代码被执行到**」的比例，**不等于「被正确验证」**——它是发现「没测到的地方」的工具，不是质量终点。高覆盖率可能断言全错，低覆盖率可能关键路径已覆盖。
- **用法**：

```bash
go test -coverprofile=cover.out ./...
go tool cover -func=cover.out      # 按函数看
go tool cover -html=cover.out      # 生成可视化报告
```

- **覆盖率类型**：Go 默认报「语句覆盖」（statement coverage）；分支/条件覆盖需额外工具。**100% 语句覆盖 ≠ 无 bug**。
- **正确看待**：① 用它找盲区（哪些分支从没跑过），而非设 KPI；② 对核心逻辑（支付状态机、鉴权）要求高覆盖，对 DTO/生成代码不强求；③ 更有效的补充是**变异测试**（改坏代码看测试是否失败）与高质量断言。
- **版本基线**：本仓库 Go 用 `testing` 原生覆盖率，稳定能力，配合 CI 出报告即可。

**⚠️ 常见误区**：① 为凑覆盖率写「无断言测试」（只调用不校验）；② 把 80% 当硬性红线逼团队写垃圾用例；③ 忽略 `cover.out` 里被生成代码/桩代码拉高的虚高数字。

**📝 一句话总结**：覆盖率是找盲区的仪表盘不是质量 KPI；`go test -coverprofile` + `go tool cover -html` 看可视化，核心路径优先、拒绝无断言凑数。

---

### Q8: Go benchmark 怎么写？`b.ReportAllocs()` 与 `benchstat` 怎么用？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：`testing.B`、`b.N`、`b.ReportAllocs()`、`b.ResetTimer()`、benchstat、性能回归。

**💡 记忆关键词**：`BenchmarkXxx(b *testing.B)`、`b.N` 自适应、`ReportAllocs`、`ResetTimer`、`benchstat` 对比

**答案要点**：
- **结论**：基准测试用 `func BenchmarkXxx(b *testing.B)`，被测代码放在 `for i := 0; i < b.N; i++` 循环里，**`b.N` 由框架按耗时自适应调整**，保证统计稳定；`go test -bench` 才算基准（普通 `-run` 不跑）。
- **骨架**：

```go
func BenchmarkParse(b *testing.B) {
    data := prepare()          // 准备放在计时外
    b.ReportAllocs()           // 报告 allocs/op 与 B/op
    b.ResetTimer()             // 重置准备阶段耗时
    for i := 0; i < b.N; i++ {
        _ = parse(data)
    }
}
```

- **关键 API**：`b.ReportAllocs()`（内存分配次数/字节）、`b.SetBytes(n)`（算 MB/s）、`b.ResetTimer()` / `b.StopTimer()` / `b.StartTimer()`（排除准备开销）、`b.RunParallel`（测并发场景）。
- **benchstat**：Go 官方 `golang.org/x/perf/cmd/benchstat`，对两次 `go test -bench -count=5` 的结果做统计对比，给出「提升/下降 x% 且是否显著」，避免肉眼比较噪声。
- **防优化**：编译器可能把「结果没人用」的调用优化掉，常用包级变量 `var sink` 承接结果。
- **本仓库落地**：7-03 性能剖析章节的 `pprof` 与 benchmark 是配套的——先 benchmark 量化，再 pprof 定位热点。

**⚠️ 常见误区**：① 把准备数据放进计时循环（数字虚高）；② 只看 ns/op 忽略 allocs/op（GC 压力藏在这里）；③ 跑一次就下结论，不看方差——应 `-count≥5` + benchstat。

**📝 一句话总结**：benchmark 用 `b.N` 自适应循环 + `ReportAllocs` 看内存，`ResetTimer` 排除准备开销；对比性能用多次 `benchstat`，别凭单次数字拍脑袋。

---

### Q9: Go 的 fuzz 模糊测试是什么？和单元测试有何不同？

**难度**：⭐⭐⭐ | **频率**：📖 了解

**考点**：`FuzzXxx(f *testing.F)`、语料种子、Go 1.18+、 CVE 发现、`-fuzz`。

**💡 记忆关键词**：`FuzzXxx`、seed corpus、`f.Add`、`f.Fuzz`、`-fuzz`、最小化复现

**答案要点**：
- **结论**：模糊测试让框架**自动生成海量随机/变异输入**去撞被测函数，专治「边界没想到」的 bug（解析、反序列化、解码器等），Go 1.18 起**内置**于 `testing` 包。
- **骨架**：

```go
func FuzzParse(f *testing.F) {
    f.Add("hello")               // 种子语料
    f.Fuzz(func(t *testing.T, s string) {
        _, _ = Parse(s)          // 只要不 panic/挂死即视为通过
    })
}
```

- **运行**：`go test` 默认只跑种子语料（当普通测试）；加 `-fuzz=FuzzParse` 才真正变异；发现失败会把**最小化后的输入**写入 `testdata/fuzz/` 作为回归用例。
- **与单测区别**：单测是「人想好的固定用例 + 明确期望」；fuzz 是「机器生成的海量输入 + 不变式（不 panic、幂等、往返一致）」。二者互补。
- **不变式设计**：常用性质如 `encode(decode(x)) == x`、`f(x)` 不 panic、结果恒非负——这是 property-based 思路。
- **成熟度**：Go 1.18+ 稳定能力；当前主线中 fuzz 在安全审计（发现 panic/越界）场景价值高。

**📝 一句话总结**：fuzz 用 `FuzzXxx` + 种子语料让框架生成输入撞边界，发现 panic 自动最小化入库；单测验期望、fuzz 验不变式，互补而非替代。

---

### Q10: `testing/synctest` 如何解决并发测试的不确定性？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：`testing/synctest`、`synctest.Run`/`Wait`、虚拟时钟、`time.Sleep` 治理、Go 1.24+。

**💡 记忆关键词**：`synctest.Run`、`synctest.Wait`、虚拟时间、确定性、替代 Sleep

**答案要点**：
- **结论**：`testing/synctest`（**Go 1.24+ 可用**）为并发测试提供一个**隔离的 goroutine bubble 与虚拟时钟**：在 bubble 内的 `time.Sleep`/定时器由测试框架精确推进，只有所有 goroutine 都阻塞时才前进时间，从而**确定性地**复现「等待超时」「定时唤醒」等时序，不再靠真实 `time.Sleep` 赌运气。
- **骨架**：

```go
func TestTimeout(t *testing.T) {
    synctest.Run(func() {
        ch := make(chan int)
        go func() { time.Sleep(time.Second); ch <- 1 }()
        synctest.Wait()          // 等所有 goroutine 稳定阻塞
        // 虚拟时钟推进 1s，ch 立刻就绪，无需真实等待
        select {
        case v := <-ch:
            // assert v
        default:
            t.Fatal("not ready")
        }
    })
}
```

- **解决什么**：传统并发测试写 `time.Sleep(10*time.Millisecond)`「等一等」，机器慢就 flaky、机器快也浪费时间；synctest 让时间推进与 goroutine 调度**可预测**。
- **约束**：bubble 间通过 channel 通信；`synctest.Wait()` 断言所有 goroutine 已阻塞；不能跨 bubble 直接共享非 channel 状态。
- **版本基线**：本仓库 `go.mod = go 1.27.2`，稳定 Go 为 1.27.5，**synctest 在 1.24+ 可用**，面试可放心讲，但要标注「1.24+」。

**⚠️ 常见误区**：① 以为是 thread 而非 goroutine 级隔离；② 在 bubble 外用真实 I/O 阻塞（虚拟时钟推不动）；③ 还在用一堆 `time.Sleep` 硬等导致 flaky——正解是 synctest 或 channel 同步。

**📝 一句话总结**：`testing/synctest`（Go 1.24+）用虚拟时钟 + goroutine bubble 让并发测试确定性执行，是 `time.Sleep` 式 flaky 测试的正解。

---

### Q11: 如何用 `httptest` 做 HTTP 集成测试？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：`httptest.NewRecorder`、`httptest.NewServer`、`ServeHTTP`、Gin `TestMode`、handler 测试。

**💡 记忆关键词**：`httptest.NewRecorder`、`NewServer`、`router.ServeHTTP`、`gin.TestMode`、无真实端口

**答案要点**：
- **结论**：`net/http/httptest` 提供内存级 HTTP 工具，**无需监听真实端口**即可测 handler：`NewRecorder` 捕获响应（快、纯 handler 级），`NewServer` 起真实本地服务（测客户端/完整网络栈）。
- **两种模式**：

| 方式 | 用法 | 适用 |
|------|------|------|
| `httptest.NewRecorder()` | `router.ServeHTTP(w, req)` | 测 Gin/chi handler，最快 |
| `httptest.NewServer(handler)` | 拿真实 URL 用 `http.Get` | 测 HTTP 客户端、需要真实连接 |
| `NewUnstartedServer` | 手动 `Start()` | 需自定义配置时 |

- **本仓库靶子**：`internal/auth/service_test.go` 里 `gin.SetMode(gin.TestMode)` + `httptest.ResponseRecorder` + `readBody(t, w, &v)` 就是标准写法；`t.Setenv` 注入固定 JWT 密钥，避免依赖运行时随机口令。
- **要点**：① 设为 `gin.TestMode` 关掉 debug 日志；② 请求体用 `strings.NewReader` 构造；③ 断言 status + body JSON；④ 与外部依赖（DB/第三方）配合时用 fake 或 testcontainers。

**🔁 前端类比**：`httptest.NewServer` ≈ MSW / `mswjs` 起 mock 服务拦截请求；`Recorder + ServeHTTP` ≈ Supertest 直接打 Express app 不经网络；`readBody` 解 JSON ≈ `await res.json()`。

**⚠️ 常见误区**：① 忘了 `gin.SetMode(gin.TestMode)`，日志刷屏；② 测试依赖真实外部服务导致 CI 不稳；③ 测 handler 却真起端口，慢且端口冲突。

**📝 一句话总结**：`httptest.NewRecorder` + `ServeHTTP` 纯内存测 handler 最快，需要真实网络栈用 `NewServer`；本仓库 auth 测试就是范例。

---

### Q12: 测试分层金字塔是什么？fake / stub / mock / spy 如何选型？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：测试金字塔、测试替身分类、fake/stub/mock/spy、集成 vs 单元取舍。

**💡 记忆关键词**：金字塔、单元多端到端少、Fake 有行为、Stub 给固定值、Mock 验交互、Spy 记录调用

**答案要点**：
- **结论**：测试金字塔 = **底层大量快而确定的单元测试 + 中层适量集成测试 + 顶层少量端到端测试**；越往上越慢越贵越脆，比例大致 7:2:1。反模式是「冰淇淋蛋筒」（端到端多、单元少）——慢且难定位。
- **测试替身选型表**：

| 替身 | 核心特征 | 何时用 | Go 落地 |
|------|----------|--------|---------|
| **Fake** | 有**真实行为**的轻量实现（内存版 repo） | 需要逻辑跑通、状态可查 | 内存 map 实现 `UserRepo` |
| **Stub** | 返回**预设固定值**，不校验调用 | 只需喂数据给被测 | 手写返回固定值的接口 |
| **Mock** | 预设**期望**并校验调用（次数/参数/顺序） | 验证交互契约 | gomock EXPECT |
| **Spy** | 包装真实对象**记录调用**再转发 | 想观察又不改行为 | 手写包装 + 计数 |

- **选型口诀**：要**验证交互**用 mock；只**喂数据**用 stub/fake；想**观察真实调用**用 spy。Fake 比 mock 更抗重构（不绑死调用次数）。
- **本仓库落地**：`auth` 测 handler 用 httptest + 固定 env（近似 stub/fake），`payment` 状态机纯逻辑用表驱动单测——正是「底层多、上层少」的体现。

**🔁 前端类比**：测试金字塔 ≈ 前端「大量 Vitest 单测 + 少量 RTL 组件测 + 更少 Playwright e2e」；Fake ≈ MSW handler 有真实响应逻辑；Stub ≈ `mockReturnValue`；Mock ≈ `toHaveBeenCalledWith` 验交互；Spy ≈ `vi.spyOn` 包装真实函数。

**⚠️ 常见误区**：① 所有依赖都上 mock，测试与实现强耦合，一重构全挂；② 金字塔倒置，e2e 当成主力导致 CI 又慢又飘；③ 分不清 fake 和 stub，把「有行为」和「给固定值」混为一谈。

**📝 一句话总结**：测试金字塔倡导「单元多、端到端少」；替身选型——验交互用 mock、喂数据用 stub/fake、观察用 spy，抗重构优先 fake。

---

### Q13: flaky 测试（不稳定测试）的成因有哪些？如何治理？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：flaky 成因、共享状态、时间/随机、并发竞态、`-count`/`-race`/synctest、隔离。

**💡 记忆关键词**：共享状态、`time.Sleep`、随机端口、竞态、`-count=N`、`-race`、隔离

**答案要点**：
- **结论**：flaky（时好时坏）测试的根因几乎都是**不确定性**：共享可变状态、真实时间/睡眠、随机数、并发竞态、外部依赖、顺序依赖。治理核心是**消除不确定性 + 能复现**。
- **成因与对策表**：

| 成因 | 表现 | 对策 |
|------|------|------|
| 共享全局状态 | 单独跑过、一起跑挂 | 每例重置、禁 `t.Parallel` 共享、用 t.TempDir |
| `time.Sleep` 等时序 | 慢机器挂 | channel 同步 / `testing/synctest` 虚拟时钟 |
| 随机数/时间 | 偶发边界失败 | 注入固定随机源、mock `time.Now` |
| 数据竞争 | `-race` 报警 | 加锁/channel 修竞态 |
| 固定端口/外部服务 | 端口占用、网络抖动 | `httptest` 随机端口、fake 依赖 |
| 用例顺序依赖 | 换序就挂 | 每例独立 setup/teardown |

- **复现手法**：`go test -run Xxx -count=100` 反复跑；`-race` 抓竞态；CI 记录 flaky 用例。
- **治理流程**：先稳定复现 → 定位不确定性来源 → 用注入/同步/隔离消除 → 拿不到就 quarantine（隔离并建 issue），别长期容忍。
- **版本基线**：Go 1.24+ 的 `testing/synctest`（见 Q10）是治理「时间型 flaky」的新武器。

**⚠️ 常见误区**：① 失败就无脑重跑 CI（掩盖问题）；② 用 `time.Sleep` 加长等待「碰运气」；③ flaky 用例长期 `t.Skip` 了事，技术债越滚越大。

**📝 一句话总结**：flaky 源于共享状态/睡眠/随机/竞态；用 `-count` 复现、`-race` 抓竞态、synctest/channel/注入消除不确定性，别靠重跑掩盖。

---

### Q14: 谈谈 TDD 在 Go 项目中的实践边界。

**难度**：⭐⭐ | **频率**：📖 了解

**考点**：TDD 红-绿-重构、适用边界、Go 生态态度、测试 permutations。

**💡 记忆关键词**：红绿重构、先写测试、适用纯逻辑、不迷信、测试是反馈非教条

**答案要点**：
- **结论**：TDD（测试驱动开发）遵循「**红 → 绿 → 重构**」：先写一个失败测试，再写最小实现通过，最后重构。Go 生态务实——**不强制全程 TDD**，但对**边界清晰的纯逻辑**（状态机、解析器、算法）价值高。
- **适合 TDD**：行为可用明确输入/输出描述的模块（本仓库 `payment` 状态转移、`schema` 校验）——表驱动 + 红绿循环非常顺手。
- **不适合/需妥协**：① UI、探索性/一次性代码；② 依赖外部系统难以快速反馈的场景（应先抽接口/fake）；③ 需求还在剧烈变动时先写测试反而拖累。
- **实践边界**：TDD 是**反馈工具**不是宗教——目标是快速反馈与可回归，不是「测试行数覆盖率」。过度 TDD 会导致为凑红绿写大量琐碎用例。
- **与表驱动结合**：TDD 的最小实现阶段先让 1 个用例变绿，再逐步往表里加边界，是 Go 里更自然的节奏。

**📝 一句话总结**：TDD 是「红-绿-重构」的反馈手段，适合边界清晰的纯逻辑，Go 生态务实不迷信；目标是可回归与快反馈，不是教条式流程。

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优

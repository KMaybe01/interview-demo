# 篇六 · 微服务、分布式与云原生 · 30 Linux 与线上运维排查

> **定位**：常用命令、进程与资源、IPC、日志与线上排查
> **面试权重**：🔥🔥🔥 常考 ｜ **前置**：6-29
> **🔁 前端类比**：Chrome DevTools Performance 面板 → `top` / `vmstat` / `strace` / `perf`，都是「先观测再下结论」

## 🧭 核心考点

- 进程管理与信号、僵尸/孤儿进程
- CPU/内存/磁盘/网络的观测命令与判读
- 进程间通信：管道、共享内存、信号、socket
- systemd、cron 与日志（journalctl）
- 线上问题排查的标准动作

## 📑 本篇题目索引（共 21 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | 什么是 Linux？ | ⭐ | 📖 了解 |
| Q2 | UNIX 和 Linux 有什么区别？ | ⭐ | 📖 了解 |
| Q3 | 什么是 Linux 内核？ | ⭐⭐ | 📌 常考 |
| Q4 | Linux 的基本组件是什么？ | ⭐⭐ | 📌 常考 |
| Q5 | Linux 的体系结构 | ⭐⭐ | 📌 常考 |
| Q6 | BASH 和 DOS 之间的基本区别是什么？ | ⭐ | 📖 了解 |
| Q7 | Linux 开机启动过程？ | ⭐⭐ | 📌 常考 |
| Q8 | Linux 系统缺省的运行级别？ | ⭐ | 📖 了解 |
| Q9 | Linux 有哪些进程间通信方式？ | ⭐⭐⭐ | 🔥 高频 |
| Q10 | Linux 有哪些系统日志文件？ | ⭐ | 📖 了解 |
| Q11 | Linux 系统安装多个桌面环境有帮助吗？ | ⭐ | 📖 了解 |
| Q12 | 什么是交换空间（Swap）？ | ⭐⭐ | 📌 常考 |
| Q13 | 什么是 ROOT 帐户？ | ⭐ | 📖 了解 |
| Q14 | 什么是 LILO？ | ⭐ | 📖 了解 |
| Q15 | 什么是 BASH？ | ⭐ | 📖 了解 |
| Q16 | 什么是 CLI？ | ⭐ | 📖 了解 |
| Q17 | 什么是 GUI？ | ⭐ | 📖 了解 |
| Q18 | 开源的优势是什么？ | ⭐ | 📖 了解 |
| Q19 | GNU 项目的重要性是什么？ | ⭐ | 📖 了解 |
| Q20 | 线上性能问题的诊断命令矩阵是怎样的（CPU/内存/磁盘/网络）？ | ⭐⭐⭐ | 🔥 高频 |
| Q21 | 部署 Go 服务要关注哪些内核参数和 ulimit？ | ⭐⭐⭐ | 📌 常考 |

**💻 练手（能写代码）**：本篇 Q20（命令矩阵）/Q21（内核参数与 ulimit）是 [总纲 §14.6（Step 6 工程化收尾）](./00-总纲-学习路径与知识地图.md#14-从零写一个全栈项目动手清单) 上线验收的必备技能——动手用 `top/vmstat/ss/lsof/strace` 在你本地起的 Go 服务上复现一次「fd 泄漏」或「goroutine 暴涨」的排查（对照 [1-03 Q20](./2-05-goroutine-channel与select.md)），把命令判读写成排查 SOP。

---

### Q1: 什么是 Linux？

**难度**：⭐ | **频率**：📖 了解

**考点**：开源 OS、内核、发行版

**💡 记忆关键词**：开源内核、发行版、服务器主导

**答案要点**：
- Linux 是开源的类 Unix 操作系统内核
- 由 Linus Torvalds 于 1991 年发布
- 发行版：Ubuntu、CentOS、Debian、Alpine 等
- 服务器领域占据主导地位（90%+）

**📝 一句话总结**：Linux 开源类 Unix，发行版多服务器主；内核管理硬资源，生态强大占主导。

---

### Q2: UNIX 和 Linux 有什么区别？

**难度**：⭐ | **频率**：📖 了解

**考点**：开源、版权、兼容性

**💡 记忆关键词**：商业开源、POSIX兼容、代码独立

**答案要点**：
- UNIX 是商业系统（AIX、HP-UX、Solaris），收费
- Linux 是开源免费，兼容 POSIX 标准
- Linux 借鉴 UNIX 设计理念，但代码独立编写

**📝 一句话总结**：UNIX 商业收费贵，Linux 开源免费对；POSIX 标准来兼容，代码独立不抄袭。

---

### Q3: 什么是 Linux 内核？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：核心组件、硬件抽象、系统调用

**💡 记忆关键词**：核心组件、硬件管理、系统调用

**答案要点**：
- 内核是操作系统的核心，管理硬件资源
- 职责：进程管理、内存管理、文件系统、设备驱动、网络
- 通过系统调用（syscall）为用户程序提供服务

**📝 一句话总结**：内核系统最核心，五大职责管资源；进程内存文件网，系统调用服务忙。

---

### Q4: Linux 的基本组件是什么？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：内核、Shell、文件系统、工具

**💡 记忆关键词**：内核Shell、文件系统、系统工具

**答案要点**：
- 内核（Kernel）：核心
- Shell：命令行解释器（bash、zsh）
- 文件系统：ext4、xfs、btrfs
- 系统工具：ls、grep、awk、sed 等
- 图形界面（可选）：X11、Wayland

**📝 一句话总结**：内核核心Shell壳，文件系统工具多；图形界面可选项，五大组件构Linux。

---

### Q5: Linux 的体系结构

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：用户空间、内核空间、系统调用

**💡 记忆关键词**：用户空间、内核空间、syscall隔离

**答案要点**：

```mermaid
graph TD
    A[用户空间 User Space] --> B[应用程序 Applications]
    A --> C[Shell bash/zsh]
    A --> D[系统工具 ls/grep/awk]

    B --> E[系统调用接口 syscall]
    C --> E
    D --> E

    E --> F[内核空间 Kernel Space]
    F --> G[进程管理]
    F --> H[内存管理]
    F --> I[文件系统]
    F --> J[设备驱动]
    F --> K[网络栈]

    G --> L[硬件 Hardware]
    H --> L
    I --> L
    J --> L
    K --> L

    style A fill:#e3f2fd
    style F fill:#fff3e0
    style L fill:#e8f5e9
```

**📝 一句话总结**：用户空间应用 Shell，内核空间进程内存；系统调用接口连，两层架构隔离清。

---

### Q6: BASH 和 DOS 之间的基本区别是什么？

**难度**：⭐ | **频率**：📖 了解

**考点**：脚本语言、大小写、路径

**💡 记忆关键词**：大小写敏感、路径分隔、脚本强大

**答案要点**：
- BASH 是 Linux 的 Shell，DOS 是 Windows 的命令行
- BASH 区分大小写，DOS 不区分
- 路径分隔符：BASH 用 `/`，DOS 用 `\`
- BASH 脚本功能强大，支持管道、重定向

**📝 一句话总结**：BASH 大小写敏感，DOS 不区路径反；管道重定向强大，脚本功能胜一筹。

---

### Q7: Linux 开机启动过程？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：BIOS → GRUB → Kernel → Init → Login

**💡 记忆关键词**：BIOS自检、GRUB引导、systemd启动

**答案要点**：
1. BIOS/UEFI 自检
2. 引导加载器（GRUB）加载内核
3. 内核初始化，挂载根文件系统
4. Init 系统（systemd）启动服务
5. 进入登录界面

```mermaid
graph LR
    A[BIOS/UEFI 自检] --> B[GRUB 引导加载]
    B --> C[Kernel 初始化]
    C --> D[挂载根文件系统]
    D --> E[systemd 启动服务]
    E --> F[登录界面]

    style A fill:#ffebee
    style B fill:#fff9c4
    style C fill:#e8f5e9
    style D fill:#e3f2fd
    style E fill:#f3e5f5
    style F fill:#e0f2f1
```

**📝 一句话总结**：BIOS 自检GRUB引，内核挂载文件系；systemd 启动服务，登录界面完成启。

---

### Q8: Linux 系统缺省的运行级别？

**难度**：⭐ | **频率**：📖 了解

**考点**：runlevel、systemd target

**💡 记忆关键词**：runlevel、systemd target、默认级别

**答案要点**：
- 传统 runlevel：0(关机)、1(单用户)、2-4(多用户)、5(图形)、6(重启)
- systemd 替代：multi-user.target（3）、graphical.target（5）
- 默认：multi-user.target（服务器）或 graphical.target（桌面）

**📝 一句话总结**：runlevel 零到六，systemd target 替；服务器选多用户，桌面图形默认启。

---

### Q9: Linux 有哪些进程间通信方式？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：管道、消息队列、共享内存、信号、Socket

**💡 记忆关键词**：管道消息、共享内存、信号Socket

**答案要点**：
- **管道**（Pipe）：匿名管道（父子进程）、命名管道（FIFO）
- **消息队列**：System V / POSIX
- **共享内存**：最快 IPC，需配合同步机制
- **信号**（Signal）：异步通知
- **Socket**：跨机器通信

**📝 一句话总结**：管道消息共享内存，信号异步Socket通；五种方式各不同，场景选择看需求。

---

### Q10: Linux 有哪些系统日志文件？

**难度**：⭐ | **频率**：📖 了解

**考点**：/var/log、syslog、journalctl

**💡 记忆关键词**：var/log、认证日志、journalctl

**答案要点**：
- `/var/log/messages`：系统日志
- `/var/log/syslog`：系统活动
- `/var/log/auth.log`：认证日志
- `/var/log/kern.log`：内核日志
- `journalctl`：systemd 日志查询

**📝 一句话总结**：var/log 下日志多，messages 系统 syslog 活；auth 认证 kern 核，journalctl 查 systemd。

---

### Q11: Linux 系统安装多个桌面环境有帮助吗？

**难度**：⭐ | **频率**：📖 了解

**考点**：资源占用、切换、不推荐

**💡 记忆关键词**：多桌面、资源占用、不推荐

**答案要点**：
- 可以安装多个（GNOME、KDE、XFCE），但不推荐
- 增加磁盘占用和潜在冲突
- 可通过显示管理器切换

**📝 一句话总结**：多桌面可装不推，资源占用冲突随；显示管理器来切换，单一环境最稳妥。

---

### Q12: 什么是交换空间（Swap）？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：虚拟内存、磁盘扩展、OOM

**💡 记忆关键词**：磁盘扩展、页面换出、性能下降

**答案要点**：
- Swap 是磁盘上的虚拟内存扩展
- 物理内存不足时，将不活跃页面移到 Swap
- 性能远低于物理内存
- 设置：`swapon`、`swapoff`、`/etc/fstab`

**📝 一句话总结**：Swap 磁盘扩内存，不活跃页移出去；性能远低物理内，swapon 命令来配置。

---

### Q13: 什么是 ROOT 帐户？

**难度**：⭐ | **频率**：📖 了解

**考点**：超级用户、权限、安全

**💡 记忆关键词**：超级用户、UID0、sudo提权

**答案要点**：
- root 是 Linux 的超级用户，拥有最高权限
- UID 为 0
- 建议日常使用普通用户 + `sudo` 提权

**📝 一句话总结**：root 超级 UID 零，最高权限无限制；日常用户加 sudo，安全最佳是此理。

---

### Q14: 什么是 LILO？

**难度**：⭐ | **频率**：📖 了解

**考点**：旧版引导加载器、GRUB 替代

**💡 记忆关键词**：旧版引导、GRUB替代、功能有限

**答案要点**：
- LILO（Linux Loader）是早期 Linux 引导加载器
- 已被 GRUB 取代
- 不支持从网络启动等现代功能

**📝 一句话总结**：LILO 早期引导器，GRUB 取代成历史；网络启动不支持，现代系统不再使。

---

### Q15: 什么是 BASH？

**难度**：⭐ | **频率**：📖 了解

**考点**：Bourne Again Shell、默认 Shell、脚本

**💡 记忆关键词**：Bourne Again、默认Shell、脚本编程

**答案要点**：
- BASH 是 Bourne Again Shell 的缩写
- Linux 默认 Shell
- 支持变量、管道、重定向、脚本编程

**📝 一句话总结**：BASH 全称 Bourne Again，Linux 默认 Shell 强；变量管道重定向，脚本编程样样行。

---

### Q16: 什么是 CLI？

**难度**：⭐ | **频率**：📖 了解

**考点**：命令行界面、效率、自动化

**💡 记忆关键词**：命令行、自动化、资源低耗

**答案要点**：
- CLI（Command Line Interface）命令行界面
- 通过文本命令与系统交互
- 适合自动化、远程管理、资源占用低

**📝 一句话总结**：CLI 命令行交互，文本命令效率高；自动化和远程管，资源占用最低调。

---

### Q17: 什么是 GUI？

**难度**：⭐ | **频率**：📖 了解

**考点**：图形界面、易用性、资源消耗

**💡 记忆关键词**：图形界面、窗口图标、资源消耗

**答案要点**：
- GUI（Graphical User Interface）图形用户界面
- 通过窗口、图标、菜单交互
- 适合普通用户，资源消耗较高

**📝 一句话总结**：GUI 图形用户界面，窗口图标菜单全；普通用户易上手，资源消耗比较高。

---

### Q18: 开源的优势是什么？

**难度**：⭐ | **频率**：📖 了解

**考点**：透明、协作、安全、自由

**💡 记忆关键词**：代码透明、社区协作、免费定制

**答案要点**：
- 代码透明，可审计安全性
- 社区协作，快速迭代
- 免费使用，无供应商锁定
- 可定制修改

**📝 一句话总结**：开源代码透明审，社区协作迭代勤；免费使用无锁定，定制修改自由行。

---

### Q19: GNU 项目的重要性是什么？

**难度**：⭐ | **频率**：📖 了解

**考点**：自由软件、GPL、工具链

**💡 记忆关键词**：自由软件、GPL许可、核心工具

**答案要点**：
- GNU 项目由 Richard Stallman 发起，目标是创建自由操作系统
- 提供了 GCC、GDB、bash、coreutils 等核心工具
- GPL 许可证保障软件自由
- Linux 内核 + GNU 工具 = 完整的 GNU/Linux 系统

**📝 一句话总结**：GNU 项目自由始，Stallman 发起创系统；GCC GDB bash 全，GPL 许可保自由。

---

### Q20: 线上性能问题的诊断命令矩阵是怎样的（CPU/内存/磁盘/网络）？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：top/vmstat/pidstat、free、iostat、ss/lsof、strace 的判读方法论。

**💡 记忆关键词**：top 看全局、vmstat r/wa、pidstat 定位进程、free 看 available、iostat util%、ss 看 Recv-Q/Send-Q、lsof 查句柄、strace 抓现场、D=IO 瓶颈 R=CPU 瓶颈

**答案要点**：
- **CPU**：`top`（load1/5/15、us/sy/wa 分项）、`vmstat 1`（`r` 队列 > CPU 数 = 调度瓶颈、`wa` 高 = 在等 IO）、`pidstat -u 1` 下钻到具体进程/线程。
- **内存**：`free -m`（**available 才是真实可用**，不能只看 free 列）、`vmstat` 的 `si`/`so`（换页 = 内存不足的信号）。
- **磁盘**：`iostat -xz 1`（`util%` 接近 100 = 饱和、`await` 高 = 慢盘）、`df -h`（容量）、`du -sh`（目录占用）。
- **网络**：`ss -tan`（ESTAB/TIME-WAIT 分布；**Recv-Q/Send-Q 堆积 = 对端不收或应用不读**）、`netstat -i`（协议错误/丢包计数）。
- **进程/文件**：`lsof -p PID`（句柄泄漏排查）、`pidstat -d`（进程级磁盘 IO）。
- **系统调用**：`strace -cp PID`（统计各类系统调用耗时占比，抓「现场」）。
- **判读方法论**：先 `top` 看全局 → 用 pidstat/ss 定位到进程 → strace/perf 抓现场；**D 状态进程多 = IO 瓶颈，R 状态多 = CPU 瓶颈，Z = 僵尸进程**要清理。
- **加分**：Go 服务先 `gops` 看 goroutine 数再决定下一步（见 7-35）。

**🔁 前端类比**：和 Chrome DevTools Performance 面板一个思路——先看整体火焰图/帧率定位瓶颈区，再下钻到具体函数；线上就是先 `top` 再 `pidstat`/`strace`，都是「先观测再下结论」。

**⚠️ 常见误区**：把 `free` 列的剩余内存当可用内存（Linux 会拿内存做缓存，要看 available）；load 高就断定是 CPU 问题（可能是 `wa` 高的 IO 等待把 load 抬上去）。

**📝 一句话总结**：top 看全局、pidstat/ss 定位进程、strace/perf 抓现场；D 多 IO 瓶颈、R 多 CPU 瓶颈，free 要看 available。

---

### Q21: 部署 Go 服务要关注哪些内核参数和 ulimit？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：文件描述符上限、accept 队列、TIME_WAIT 复用、keepalive 与持久化配置。

**💡 记忆关键词**：ulimit -n 65535+、somaxconn、tcp_tw_reuse、tcp_keepalive_*、fs.file-max、limits.conf/systemd LimitNOFILE、容器 securityContext 继承

**答案要点**：
- **`ulimit -n`**：单进程文件描述符上限，高并发服务默认 1024 不够，**每个连接/文件都占一个 fd**，要调到 65535+。
- **`net.core.somaxconn`**：accept 队列上限，Go 默认 128，要配合 `net.Listen` 的 backlog 一起调大，否则连接已被接受但应用来不及 accept。
- **`net.ipv4.tcp_tw_reuse`**：TIME_WAIT 复用，客户端/NAT 密集发起连接的场景可显著缓解端口耗尽。
- **`net.ipv4.tcp_keepalive_*`**：keepalive 探测时间，及时发现并回收死连接，避免占用 fd 与内存。
- **`fs.file-max`**：系统级句柄总量（与 `ulimit -n` 一起看，两者取小生效）。
- **持久化**：`/etc/security/limits.conf`，或 systemd `LimitNOFILE=65535`；**容器里注意 `securityContext` 与 ulimit 的继承**（k8s 要显式声明）。
- **加分**：TCP keepalive 与应用层心跳互补（应用层心跳见 8-41 Q8）。

**🔁 前端类比**：Node 服务上线同样要调 `ulimit -n` 与开启 keep-alive——本质都是「操作系统默认值按单机玩具场景设定，生产并发必须显式调大」。

**📝 一句话总结**：fd 上限（ulimit -n）、accept 队列（somaxconn）、TIME_WAIT 复用（tcp_tw_reuse）、keepalive 四类参数，用 limits.conf 或 systemd LimitNOFILE 持久化，容器里还要显式声明。

**🔍 面试官追问（专业视角）**：
- 「容器里 `ulimit -n` 调了但 Go 服务还是 1024，为什么？」—— 容器继承的是**容器内**的 limits（docker 默认 1048576，但 k8s 若没在 `securityContext` 声明 `ulimit`，某些 CRI 仍可能用宿主机默认）；要用 `ls /proc/<pid>/fd | wc -l` 实测进程真实 fd 数，别只看命令输出。
- 「`somaxconn` 调大到 65535 就够了？」—— 还要同步调 Go 侧 `net.ListenConfig` 的 backlog，且应用 `accept` 速率本身才是瓶颈——内核队列只是「缓冲」，消费慢照样堆积。参数调优要配合压测（[§14 Step6](./00-总纲-学习路径与知识地图.md#14-从零写一个全栈项目动手清单) 的 k6/wrk 数据）验证。

---

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优


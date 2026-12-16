# 篇五 · 存储与中间件 · 20 MongoDB 与文档数据库

> **定位**：文档模型、BSON 与聚合管道、索引与 explain、副本集/分片集群、事务代价、与 MySQL 的选型决策
> **面试权重**：🔥🔥🔥 ｜ **前置**：5-17（MySQL 与数据访问）
> **🔁 前端类比**：MongoDB 的文档 ≈ 一个 JS 对象/JSON；聚合管道 ≈ `arr.filter().map().reduce()` 的声明式流水线

## 🧭 核心考点

- 文档模型 vs 关系模型：嵌入式 vs 范式化、反规范化设计取舍
- BSON 二进制格式与数据类型（含 Decimal128、Date、ObjectId）
- `_id` 与 ObjectId 的 12 字节结构与生成规则
- CRUD 与聚合管道：`$match` / `$group` / `$lookup` / `$unwind`
- 索引类型：单字段 / 复合 / 多键 / 文本 / 地理 / 哈希 / TTL
- 执行计划 `explain`：COLLSCAN vs IXSCAN、docsExamined、keysExamined
- 副本集：Primary / Secondary / Arbiter、选举与多数派
- 读写关注：`writeConcern`（w/j/wtimeout）与 `readConcern`
- 分片集群：shard key 选择、config server、mongos 路由
- 多文档事务（4.0+）及其代价，优先反规范化
- 16MB 文档上限与 GridFS / 引用拆分
- Go `mongo-driver` 连接、连接池单例与 `bson` tag
- MongoDB vs MySQL 选型决策与「不该用 Mongo」的场景

## 📑 本篇题目索引（共 14 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | MongoDB 的文档模型与关系模型有何本质区别？ | ⭐⭐⭐ | 🔥 高频 |
| Q2 | BSON 是什么？相比 JSON 有哪些优势？支持哪些数据类型？ | ⭐⭐⭐ | 📌 常考 |
| Q3 | `_id` 是什么？ObjectId 的结构与生成规则是怎样的？ | ⭐⭐⭐ | 📌 常考 |
| Q4 | MongoDB 的基本 CRUD 操作有哪些？ | ⭐⭐ | 📌 常考 |
| Q5 | 聚合管道是什么？`$match` / `$group` / `$lookup` 各自的作用？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q6 | MongoDB 支持哪些索引类型？各自适用什么场景？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q7 | 如何用 explain 分析查询执行计划？重点看哪些字段？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q8 | 副本集是什么？Primary / Secondary / 仲裁节点各司其职？选举如何进行？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q9 | writeConcern 与 readConcern 分别控制什么？如何权衡一致性与可用性？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q10 | 分片集群由哪些组件构成？如何选择合适的 shard key？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q11 | MongoDB 支持事务吗？4.0+ 多文档事务的代价是什么？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q12 | BSON 文档 16MB 上限是怎么回事？大文档/大文件如何处理？ | ⭐⭐⭐ | 📌 常考 |
| Q13 | Go 如何用 mongo-driver 连接 MongoDB？连接池与 `bson` tag 要注意什么？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q14 | MongoDB vs MySQL 如何选型？什么时候不该用 MongoDB？ | ⭐⭐⭐⭐ | 🔥 高频 |

---

### Q1: MongoDB 的文档模型与关系模型有何本质区别？

**难度**：⭐⭐⭐ | **频率**：🔥 高频

**考点**：嵌入式 vs 范式化、反规范化、schema 灵活性、join 代价。

**💡 记忆关键词**：文档即对象、嵌入优先、反规范化、以空间换 join、schema-on-read

**答案要点**：
- **文档模型以 BSON 文档为存储单元，允许把关联数据嵌套进一个文档；关系模型以「行 + 外键」按范式拆表，靠 join 还原**。这是两者一切差异的根源。
- 版本基线：MongoDB **9.0.9**（2026-12-09）为当前主线，8.0 / 7.0 仍 LTS 支持；MongoDB 版本号 **Y 为偶数即稳定版**。Go stable 1.27.5，本仓库 `go.mod` 为 `go 1.27.2`。

| 维度 | 文档模型（MongoDB） | 关系模型（MySQL） |
|---|---|---|
| 数据组织 | 嵌套 BSON 文档，一对多可内嵌数组 | 行 + 外键，按范式拆多表 |
| schema | schema-on-read，字段可增可减（9.x 支持 schema 校验但非强制） | schema-on-write，DDL 先行 |
| 关联 | 嵌入 / `$lookup`（有限 join） | SQL JOIN，强大灵活 |
| 事务 | 单文档原子，多文档事务 4.0+ 但代价高 | 成熟 ACID + 隔离级别 |
| 扩展 | 原生分片，水平扩展友好 | 分库分表复杂 |
| 契合场景 | 数据结构多变、读多写多、层次/树形数据 | 强关系、强事务、复杂报表 |

- **设计原则**：建模围绕「应用怎么读」，读多写少且一起读的数据**嵌入**；需要独立频繁更新或无限增长的数据**引用**。

**🔁 前端类比**：文档 ≈ 你手里的一个 JS 对象/JSON，`{ user: { name, address: {...} }, tags: [...] }` 直接存，不用拆；关系模型 ≈ Redux/normalizr 把响应「范式化」成 `entities.users` + `ids` 数组，靠 ID 引用再去 join。**Mongo 的嵌入就是把「范式化」这一步省掉**，代价是同一份数据可能被冗余存多份（更新要同步）。

**📝 一句话总结**：文档模型把关联数据嵌进一个文档、以冗余换掉 join 和 schema 约束，适合结构多变与层次数据；关系模型靠范式与强事务保证一致性，两者取舍核心是「读模式 + 一致性要求」。

---

### Q2: BSON 是什么？相比 JSON 有哪些优势？支持哪些数据类型？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：Binary JSON、类型保真、长度前缀、数据类型表。

**💡 记忆关键词**：二进制JSON、类型更丰富、可遍历、长度前缀、Decimal128

**答案要点**：
- **BSON（Binary JSON）是 MongoDB 的二进制序列化格式，在 JSON 基础上补充了类型信息与长度前缀**。JSON 只有字符串/数字/布尔/null/对象/数组，BSON 多了日期、二进制、正则、ObjectId、Decimal128 等。
- **三大优势**：① **类型保真**（日期是真 `Date` 而非字符串，避免时区歧义）；② **高效遍历**（每个字段带长度前缀，解码器可跳读无需全量解析）；③ **可嵌入二进制**（binData）。
- 代价：同样的内容 BSON 通常比 JSON 略大（因为要存类型与长度字节）。

| 类型 | BSON 标识 | 典型 Go 映射 | 备注 |
|---|---|---|---|
| string / double / bool / null | 基础类型 | string / float64 / bool / nil | JSON 均有 |
| object / array | 文档 / 数组 | struct / slice | 可嵌套 |
| ObjectId | ObjectId | `primitive.ObjectID` | 12 字节主键 |
| date | UTC datetime | `time.Time` | 毫秒精度 |
| binData | binary | `primitive.Binary` | 存图片/小二进制 |
| Decimal128 | decimal | `primitive.Decimal128` | **金额首选**，避免 float 精度丢失 |
| regex / JavaScript / timestamp | 特殊 | `primitive.Regex` 等 | 内部/特殊用途 |

- **工程提示**：金额一律用 **Decimal128**（对应 MySQL `DECIMAL`），不要用 double——和关系库里「货币别用 float」是同一条铁律。

**📝 一句话总结**：BSON 是带类型与长度前缀的二进制 JSON，用略大的体积换来类型保真、快速跳读和二进制/日期/Decimal128 等 JSON 表达不了的类型。

---

### Q3: `_id` 是什么？ObjectId 的结构与生成规则是怎样的？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：默认主键、12 字节结构、单调性与热点、自定义 `_id`。

**💡 记忆关键词**：_id必唯一、4+5+3、时间戳打头、可自定义、分片避热点

**答案要点**：
- **每个文档必须有 `_id`，它是集合内唯一索引；插入时未指定则自动生成 `ObjectId`**。
- **ObjectId 共 12 字节**：`4 字节 Unix 秒级时间戳` + `5 字节随机值（进程级）` + `3 字节递增计数器`。因此 ObjectId **天生按创建时间大致有序**，可用 `ObjectId.GetTimestamp()` 反推创建时间。
- **可自定义 `_id`**：用业务唯一键（如订单号）作 `_id` 可天然幂等 + 省一个唯一索引。
- **分片注意**：若把单调递增的 `_id`/时间戳直接当 shard key，写入会集中到单个 chunk 形成**热点**；哈希片键或组合片键可缓解（见 Q10）。

```text
ObjectId 64 位示例： 507f1f77 bcf86cd799439011
                    └4B 时间┘ └─5B 随机──┘└3B 计数┘
```

**📝 一句话总结**：`_id` 是文档唯一主键，默认 ObjectId 由「时间戳 + 随机 + 计数」拼成 12 字节且大致按时间有序，可用业务键覆盖，但别拿单调递增键当分片片键。

---

### Q4: MongoDB 的基本 CRUD 操作有哪些？

**难度**：⭐⭐ | **频率**：📌 常考

**考点**：insert/find/update/delete、更新操作符、findOneAndUpdate、Go driver 映射。

**💡 记忆关键词**：InsertOne、Find/FindOne、$set/$inc、DeleteOne、FindOneAndUpdate原子

**答案要点**：
- **创建**：`insertOne()` / `insertMany()`；主键冲突报 duplicate key。
- **读**：`find(filter)` 返回游标，`findOne(filter)` 取一条；filter 为空 `{}` 表示全部。
- **更新**：`updateOne` / `updateMany`，**必须用更新操作符**——`$set` 改字段、`$inc` 自增、`$push` 追加数组、`$unset` 删字段；若直接传整文档会**替换**原文档（高危）。
- **删除**：`deleteOne` / `deleteMany`。
- **原子取改**：`findOneAndUpdate(filter, update, { returnDocument: "after", upsert: true })` 一步完成「查改返」，适合计数器、状态流转。
- Go driver 对应 `InsertOne` / `Find` / `UpdateOne` / `DeleteOne` / `FindOneAndUpdate`，filter 与 update 用 `bson.M` 或带 `bson` tag 的 struct 构造（见 Q13）。

**📝 一句话总结**：CRUD 用 `insertOne/find/updateOne/deleteOne`，更新务必带 `$set`/`$inc` 等操作符避免整文档替换，需要「改完就返回」用原子的 `findOneAndUpdate`。

---

### Q5: 聚合管道是什么？`$match` / `$group` / `$lookup` 各自的作用？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：pipeline 阶段、`$match` 下推、`$group` 分组、`$lookup` 左连接、`$unwind`。

**💡 记忆关键词**：流水线、$match先过滤、$group聚合、$lookup左连、$unwind拆数组

**答案要点**：
- **聚合管道把文档依次送过多个 stage 做变换，前一个 stage 的输出是后一个的输入**，类似数据流流水线。
- 常用阶段：

| 阶段 | 作用 | 类比 SQL |
|---|---|---|
| `$match` | 过滤文档，**尽量放最前以利用索引、减少下游数据量** | WHERE |
| `$project` | 投影/重命名字段 | SELECT 列 |
| `$group` | 按 `_id` 分组做 `sum/avg/push` 等 | GROUP BY |
| `$unwind` | 把数组拆成多条文档 | 展开数组 |
| `$lookup` | 关联另一集合（左外连接） | LEFT JOIN |
| `$sort` / `$limit` / `$skip` | 排序与分页 | ORDER BY / LIMIT |
| `$count` | 计数 | COUNT |

- **优化要点**：`$match`、`$sort` 放在管道前段可命中索引；`$lookup` 代价高，关联字段应有索引且右集合尽量小。

```mermaid
flowchart LR
    A[orders 集合] --> B[$match status:paid]
    B --> C[$unwind items]
    C --> D[$group by userId 求和]
    D --> E[$lookup users]
    E --> F[结果文档]
```

**🔁 前端类比**：聚合管道就是数据的 `pipe`：`docs.filter($match).map($project).reduce($group)`。`$match` ≈ `Array.prototype.filter`，`$group` ≈ `reduce` 按 key 累加，`$lookup` ≈ 拿到 id 列表后再 `fetch` 另一份数据做手动关联。理解成「声明式数据处理流水线」最到位。

**⚠️ 常见误区**：① 把 `$match` 写在 `$group` 之后，导致全集合扫描后才过滤，白白浪费索引；② 以为 `$lookup` 等价于 SQL join 且无成本，实际它在大集合上非常昂贵；③ 忘记 `$group` 的 `_id: null` 表示「全表聚成一组」。

**📝 一句话总结**：聚合管道是分阶段处理文档的流水线，`$match` 尽早过滤走索引、`$group` 分组聚合、`$lookup` 做有限左连接，性能关键在于让过滤和排序前置。

---

### Q6: MongoDB 支持哪些索引类型？各自适用什么场景？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：单字段/复合/多键/文本/地理/哈希/TTL、最左前缀、ESR 规则。

**💡 记忆关键词**：单字段、复合最左、多键数组、text、2dsphere、hashed、TTL过期

**答案要点**：
- **MongoDB 底层是 B+ 树索引**，与 MySQL 索引原理相通，但类型更丰富：

| 类型 | 语法/标志 | 适用场景 |
|---|---|---|
| 单字段 | `{ age: 1 }` | 单条件等值/范围查询 |
| 复合 | `{ a: 1, b: -1 }` | 多条件，遵守最左前缀；ESR（等值、排序、范围）顺序 |
| 多键 | 对数组字段建索引自动生效 | 数组元素查询，一个文档产生多个索引项 |
| 文本 | `{ title: "text" }` | 简单全文检索（能力弱于 ES） |
| 地理 | `{ loc: "2dsphere" }` | 地理位置/附近的人（`$near`） |
| 哈希 | `{ _id: "hashed" }` | 哈希分片，打散单调键 |
| TTL | `expireAfterSeconds` | 会话/日志自动过期删除 |

- **复合索引 ESR 经验**：**E**quality 等值字段在前 → **S**ort 排序字段居中 → **R**ange 范围字段最后，可让索引同时服务于过滤与排序。
- 索引有写放大：每个索引都会增加插入/更新成本，不是越多越好。

**📝 一句话总结**：MongoDB 索引基于 B+ 树，涵盖单字段、复合（最左前缀 + ESR）、多键、文本、地理、哈希与 TTL，选择时按查询模式建最少够用的索引。

---

### Q7: 如何用 explain 分析查询执行计划？重点看哪些字段？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：executionStats、COLLSCAN/IXSCAN、docsExamined、keysExamined、nReturned。

**💡 记忆关键词**：explain、IXSCAN优于COLLSCAN、docsExamined、命中率、executionTimeMillis

**答案要点**：
- 用法：`db.orders.find({ status: "paid" }).explain("executionStats")`。`allPlansExecution` 看所有候选计划，`executionStats` 看胜出计划的实际数据。
- **重点字段**：

| 字段 | 含义 | 健康信号 |
|---|---|---|
| `winningPlan.stage` | 胜出计划阶段 | `IXSCAN` 好；`COLLSCAN` 全表扫描需警惕 |
| `executionStats.totalDocsExamined` | 实际扫描文档数 | 越接近 `nReturned` 越好 |
| `executionStats.totalKeysExamined` | 扫描索引键数 | 远大于返回数说明索引选择性差 |
| `nReturned` | 返回文档数 | 与 docsExamined 对比看命中率 |
| `executionTimeMillis` | 执行耗时 | 结合数据量评估 |

- **诊断套路**：`COLLSCAN` 或 `docsExamined >> nReturned` → 缺索引或索引不符合最左前缀；`keysExamined` 大而 `nReturned` 小 → 索引选择性差（如布尔字段建索引）。

**📝 一句话总结**：explain 看 `executionStats`，优先确认走 `IXSCAN` 而非 `COLLSCAN`，再比较 `docsExamined/keysExamined` 与 `nReturned` 判断索引命中效率。

---

### Q8: 副本集是什么？Primary / Secondary / 仲裁节点各司其职？选举如何进行？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：Primary 写、Secondary 复制/读、Arbiter 投票、oplog、选举多数派。

**💡 记忆关键词**：一主多从、oplog复制、仲裁只投票、奇数节点、多数派选举、自动故障转移

**答案要点**：
- **副本集是一组维护相同数据副本的 mongod 实例，提供高可用与冗余**。
- 角色：

| 角色 | 职责 | 是否存数据 | 是否可投票 |
|---|---|---|---|
| Primary | 唯一承接写操作 | 是 | 是 |
| Secondary | 复制 Primary 的 oplog，可承接读（需配置 readPreference） | 是 | 是 |
| Arbiter（仲裁） | 仅参与投票，不存数据、不复制 | 否 | 是 |

- **复制原理**：Primary 把写操作记录到 **oplog**，Secondary 拉取并重放，从而最终一致。
- **选举**：主节点失联后，Secondary 发起选举，**需获得「多数派」（>50%）投票**才能当选，因此成员数一般取**奇数**（3/5/7）；Arbiter 用于凑够票数、避免偶数脑裂，但**不提供数据冗余**，生产上更推荐奇数个数据节点。
- 故障转移期间短暂不可写，客户端需能重试。

```mermaid
flowchart TB
    P[Primary 写+oplog] -->|复制 oplog| S1[Secondary]
    P -->|复制 oplog| S2[Secondary]
    P -.->|心跳/投票| A[Arbiter 仅投票]
    S1 -.->|选举| S2
```

**⚠️ 常见误区**：① 以为仲裁节点能存数据/提供读——它只投票；② 偶数个节点反而更容易因平分票选不出主，应凑奇数；③ 以为 Secondary 读一定是最新的——复制有延迟，默认可能读到旧数据。

**📝 一句话总结**：副本集用「一主多从 + oplog 复制 + 多数派选举」实现高可用，Primary 写、Secondary 复制/可读、Arbiter 只投票凑奇数，主挂了自动故障转移。

---

### Q9: writeConcern 与 readConcern 分别控制什么？如何权衡一致性与可用性？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：w/j/wtimeout、readConcern 级别、readPreference、CAP 权衡。

**💡 记忆关键词**：writeConcern写确认、w:majority、j日志、readConcern读级别、snapshot、一致性换可用性

**答案要点**：
- **writeConcern 控制「写操作要被多少个节点确认才算成功」**：
  - `w: 1`（默认）只要 Primary 确认；`w: "majority"` 要多数派确认， durability 更强；`w: 0` 不等待确认（最快但可能丢）。
  - `j: true` 要求写入 journal 落盘；`wtimeout` 超时时间，避免无限等待。
- **readConcern 控制「读操作看到什么一致性的数据」**：`local`（默认，读本地最新）、`available`、`majority`（已被多数派确认的，避免回滚读）、`snapshot`（快照读，用于事务）。
- **readPreference 决定「读发往哪个节点」**：`primary`（默认强一致）、`secondaryPreferred`（就近读从节点，减轻主库但可能读到旧数据）。
- **权衡**：越强的一致性（`w: majority` + `readConcern: majority` + 读主）意味着更高延迟、更低可用性；反过来追求低延迟/高可用就要容忍读到旧数据。这正是 CAP 的工程落地。

**📝 一句话总结**：writeConcern 管写要几个节点确认（`w`/`j`/`wtimeout`），readConcern 管读能看到多新（`local`/`majority`/`snapshot`），readPreference 管读发往谁；三者共同在一致性与可用性间取舍。

---

### Q10: 分片集群由哪些组件构成？如何选择合适的 shard key？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：shard/config server/mongos、chunk、片键选择、哈希 vs 范围、热点。

**💡 记忆关键词**：shard存数据、config存元数据、mongos路由、片键高基数均匀分布、哈希打散、避单调热点

**答案要点**：
- **三大组件**：

| 组件 | 职责 |
|---|---|
| shard（分片） | 实际存数据的副本集，每个分片存一部分数据 |
| config server | 存集群元数据（片键范围、chunk 分布），本身也是副本集 |
| mongos | 查询路由，客户端连它，由它把请求转发到目标分片并合并结果 |

- **片键（shard key）选择标准**：
  1. **高基数**：取值足够多，才能拆成足够多的 chunk；
  2. **分布均匀**：避免数据/写入倾斜；
  3. **查询隔离**：常用查询条件包含片键，让 mongos 能定位到少数分片（**目标查询**），否则要**广播（scatter-gather）**到所有分片；
  4. **避免单调递增键**：时间戳/自增 ID 会把写入集中到最后一个 chunk 形成热点，用**哈希片键**或复合片键（如 `{ userId: 1, createdAt: -1 }`）打散。
- 片键一旦选定**难更改**（5.0+ 支持在线 reshard，但代价高），设计初期要慎重。

**📝 一句话总结**：分片集群由存数据的 shard、存元数据的 config server 和做路由的 mongos 组成，片键要高基数、分布均匀且贴合查询，避免单调键热点——选错片键是 Mongo 水平扩展最常见的坑。

---

### Q11: MongoDB 支持事务吗？4.0+ 多文档事务的代价是什么？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：单文档原子、4.0 副本集事务、4.2 分片事务、两阶段提交、代价与替代。

**💡 记忆关键词**：单文档原子、4.0多文档、4.2分片、代价高、优先反规范化、60秒默认超时

**答案要点**：
- **MongoDB 天然保证「单个文档」操作的原子性**；很多场景靠嵌入式文档把相关数据放一个文档，就能绕开多文档事务。
- **多文档事务**：**4.0 起支持副本集上的多文档 ACID 事务，4.2 起扩展到分片集群**。基于快照隔离 + 两阶段提交实现。
- **代价**：事务期间占用连接与资源、写冲突会中止重试、默认约 60 秒超时、跨分片事务开销更大，**吞吐明显低于单文档写**。
- **工程建议**：不要把它当 MySQL 事务随手用；能用**嵌入式文档 + 反规范化 + 幂等/补偿**解决就不要开事务；事务要短小、避免跨大量文档。

**📝 一句话总结**：MongoDB 单文档天然原子，4.0+/4.2+ 才有副本集/分片的多文档事务，但代价高，首选仍是嵌入建模与反规范化，把事务当兜底手段。

---

### Q12: BSON 文档 16MB 上限是怎么回事？大文档/大文件如何处理？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：16MB 单文档上限、GridFS、引用拆分、批量写入限制。

**💡 记忆关键词**：16MB上限、防大文档拖慢、GridFS分块、引用拆分、BulkWrite分批

**答案要点**：
- **单个 BSON 文档上限 16MB**（早期为设计约束延续至今），目的是防止单文档过大拖慢查询、占满内存与网络传输；超过会报 `BSON document too large`。
- **应对方案**：
  1. **大文件/二进制** → 用 **GridFS**，把文件切成默认 255KB 的 chunk 分块存储（思想类似分片上传）；
  2. **超大数组/子文档** → 拆成独立集合用 `_id` 引用，或分页嵌入；
  3. **批量写** → `insertMany`/`BulkWrite` 的**总大小也受限**，需分批。
- **对照本仓库**：`apps/backend/internal/upload/` 的大文件分片上传 + SHA-256 就是「大对象不走数据库单文档、走分块 + 校验」的同类思路——生产上这类二进制更该放对象存储（见 5-23 MinIO）。

**📝 一句话总结**：BSON 单文档上限 16MB 旨在防止大文档拖垮查询，超出就分块（GridFS）、拆分引用或走对象存储，别硬塞进 Mongo 文档。

---

### Q13: Go 如何用 mongo-driver 连接 MongoDB？连接池与 `bson` tag 要注意什么？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：go.mongodb.org/mongo-driver、mongo.Connect、连接池单例、bson tag、上下文超时。

**💡 记忆关键词**：mongo-driver、Connect单例复用、MaxPoolSize、bson tag、omitempty、context超时

**答案要点**：
- **客户端是 `go.mongodb.org/mongo-driver`（当前主线）**；`mongo.Client` 内部自带连接池且**线程安全，应作为单例在启动时创建一次、全局复用**，切勿每个请求 `Connect`（会耗尽连接）。
- 连接池关键参数：`SetMaxPoolSize` / `SetMinPoolSize` / `SetMaxConnIdleTime` / `SetServerSelectionTimeout`，按并发量调优。
- **所有操作传 `context.Context` 并设超时**，防止慢查询拖垮服务（与前端 `fetchClient.ts` 里配 timeout、中断请求是同一种防御思想）。
- **`bson` tag** 控制 Go 字段与文档键的映射，`omitempty` 避免写入零值：

```go
type Order struct {
    ID        primitive.ObjectID `bson:"_id,omitempty"`
    UserID    string             `bson:"user_id"`
    Amount    primitive.Decimal128 `bson:"amount"`
    Tags      []string           `bson:"tags,omitempty"`
    CreatedAt time.Time          `bson:"created_at"`
}

client, err := mongo.Connect(ctx, options.Client().
    ApplyURI(uri).
    SetMaxPoolSize(50))
// client 全局复用；每个请求用带超时的 ctx
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()
_, err = client.Database("shop").Collection("orders").InsertOne(ctx, order)
```

- 类型映射：`time.Time` ↔ BSON date，`primitive.ObjectID` ↔ `_id`，金额用 `primitive.Decimal128`（避免 `float64` 精度问题，代码里用具体类型而非 `interface{}`/宽泛类型承载关键字段）。

**⚠️ 常见误区**：① 每个请求新建 `Client`，导致连接爆炸；② 忘记传 `context` 超时，接口被慢查询拖死；③ `bson` tag 写成 `json` 或漏写，导致存储键名与预期不符；④ 用 `float64` 存金额。

**📝 一句话总结**：用 `go.mongodb.org/mongo-driver` 时把 `mongo.Client` 当全局单例复用并调好连接池，每次操作传带超时的 context，用 `bson` tag 精确映射字段、金额用 Decimal128。

---

### Q14: MongoDB vs MySQL 如何选型？什么时候不该用 MongoDB？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：选型决策表、一致性需求、join 复杂度、生态与团队、反模式信号。

**💡 记忆关键词**：结构多变选文档、强事务选关系、读模式驱动、join多别用、生态成熟选MySQL

**答案要点**：
- **选型决策表**：

| 考量维度 | 选 MongoDB | 选 MySQL |
|---|---|---|
| 数据结构 | 多变、层次化、字段不固定 | 稳定、强关系、字段固定 |
| 读写模式 | 读多、整文档取用、一起读写 | 多表关联、复杂查询/报表 |
| 一致性 | 最终一致可接受、单文档原子够用 | 强 ACID、多表事务刚需 |
| join 需求 | 少，嵌入或轻量 `$lookup` | 频繁复杂 JOIN |
| 扩展方式 | 原生分片，水平扩展 | 主从 + 分库分表更复杂 |
| 查询能力 | 聚合管道，无 SQL | 成熟 SQL + BI 生态 |
| 团队/生态 | 文档/Node/前端团队上手快 | DBA 与工具链成熟 |

- **何时不该用 MongoDB**（反模式信号）：
  1. **强事务 + 多表复杂关联**（金融核心账务、订单库存强一致）——关系库更稳；
  2. 数据模型高度规范化、查询以多表 join 为主——嵌入会大量冗余、`$lookup` 性能差；
  3. 需要成熟 SQL 报表/BI、 adhoc 查询——生态不如关系库；
  4. 单机小数据量且结构稳定——引入 Mongo 的运维成本不划算。
- 现实里二者常**混用**：核心交易用 MySQL，内容/日志/用户画像等灵活数据用 Mongo，各取所长。

**📝 一句话总结**：结构多变、读整文档、水平扩展选 MongoDB；强事务、多表 join、SQL 生态选 MySQL——出现「强一致多表关联」信号时就别用 Mongo。

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优

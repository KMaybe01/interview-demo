# 篇五 · 存储与中间件 · 22 ElasticSearch 与搜索引擎

> **定位**：倒排索引、分词与 mapping、DSL 与 BM25、聚合、分片副本、近实时、深分页、别名重建与双写一致性
> **面试权重**：🔥🔥🔥 ｜ **前置**：5-20（MongoDB 与文档数据库）
> **🔁 前端类比**：倒排索引 ≈ 前端预先建好的「词 → 文档 id 列表」搜索索引；DSL ≈ 用对象拼出来的声明式查询构造器

## 🧭 核心考点

- 倒排索引原理：term / term dictionary / posting list
- analysis 分词：`analyzer = char_filter + tokenizer + token filter`
- mapping 与动态映射、`text` vs `keyword`、字段类型选择
- DSL 查询：`match` / `term` / `bool` / `range`
- 相关性评分 BM25 与 TF-IDF 思想
- query context（算分）vs filter context（不算分、可缓存）
- 聚合：bucket 聚合与 metric 聚合
- 分片（shard）与副本（replica）及容量规划
- 近实时：refresh / flush / translog 的关系
- 深度分页：`from/size` 限制、`search_after` 与 `scroll`
- 索引别名与零停机重建索引（reindex）
- 与数据库双写一致性方案（异步双写 / CDC / MQ）
- ES vs 数据库全文检索选型表、许可证变更与 OpenSearch 分支（加分）、Go 客户端 v9

## 📑 本篇题目索引（共 15 题）

| # | 题目 | 难度 | 频率 |
|---|------|------|------|
| Q1 | 什么是倒排索引？term / dictionary / posting list 分别是什么？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q2 | analysis 分词器由哪几部分组成？analyzer 的流程是怎样的？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q3 | mapping 与动态映射是什么？`text` 与 `keyword` 有何区别？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q4 | DSL 查询中 `match` / `term` / `bool` / `range` 有什么区别？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q5 | ES 的相关性评分（BM25）是怎么算的？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q6 | query context 与 filter context 有什么区别？ | ⭐⭐⭐ | 📌 常考 |
| Q7 | ES 聚合（aggregation）分哪几类？bucket 与 metric 各是什么？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q8 | ES 的分片（shard）与副本（replica）有什么作用？如何规划？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q9 | 为什么说 ES 是「近实时」的？refresh / flush / translog 是什么关系？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q10 | 深度分页怎么处理？`from/size` 有什么限制？`search_after` 与 `scroll` 怎么选？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q11 | 如何用索引别名（alias）实现零停机重建索引？ | ⭐⭐⭐⭐ | 📌 常考 |
| Q12 | ES 与数据库双写一致性如何处理？有哪些方案？ | ⭐⭐⭐⭐ | 🔥 高频 |
| Q13 | ES 与数据库全文检索如何选型？ | ⭐⭐⭐ | 📌 常考 |
| Q14 | ES 的许可证变更与 OpenSearch 分支是怎么回事？（面试加分） | ⭐⭐⭐ | 📖 了解 |
| Q15 | Go 如何操作 ES？go-elasticsearch 客户端有哪些要点？ | ⭐⭐⭐⭐ | 📌 常考 |

---

### Q1: 什么是倒排索引？term / dictionary / posting list 分别是什么？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：倒排 vs 正排、词项字典、倒排列表、分词后建立映射。

**💡 记忆关键词**：词找文档、term dictionary、posting list、正排反着来、搜索核心

**答案要点**：
- **倒排索引是「词项 → 文档列表」的映射，是 ES 能快速全文检索的根本**：先对文档分词得到 term，再记录每个 term 出现在哪些文档、多少次、什么位置。
- 三个核心概念：

| 概念 | 含义 |
|---|---|
| term（词项） | 分词后的最小索引单位 |
| term dictionary（词项字典） | 所有 term 的有序集合，支持快速定位（FST 结构） |
| posting list（倒排列表） | 每个 term 对应的「文档 id + 词频 + 位置」列表 |

- **正排索引**是「文档 id → 文档内容」，倒排把它**反**过来变成「词 → 文档 id」，所以叫倒排。
- 检索流程：查询串先分词 → 到字典里找 term → 取各自 posting list → 求交/并集 → 算分排序返回。

```text
                     倒排索引
"苹果手机" → 分词 → [苹果, 手机]
   苹果 → [doc1, doc3, doc5]
   手机 → [doc1, doc2]
   查询"苹果手机" → 两列表求交 → doc1
```

**🔁 前端类比**：假设你有一个大数组要按关键词搜，暴力做法是每次 `arr.filter(item => item.text.includes(kw))`（正排、全表扫）；提前建一个 `Map<词, Set<id>>`，搜索时 `map.get('苹果') ∩ map.get('手机')` 直接拿交集——这就是倒排索引。搜索引擎和前端搜索库的差别只是这个 Map 建在磁盘上、用了 FST + 压缩，规模大到亿级。

**📝 一句话总结**：倒排索引把「文档→词」反转为「词→文档列表」，由 term 字典定位、posting list 存文档 id，查询时求交并集再算分，是全文检索速度的根基。

---

### Q2: analysis 分词器由哪几部分组成？analyzer 的流程是怎样的？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：char_filter、tokenizer、token filter、standard/ik 分词器、大小写与停用词。

**💡 记忆关键词**：字符过滤、分词、词项过滤、三段式、ik中文、大小写归一化

**答案要点**：
- **analyzer（分词器）由三部分组成，按顺序执行**：`character filters → tokenizer → token filters`。
- 各部分职责：

| 组成 | 作用 | 例子 |
|---|---|---|
| char_filter | 分词前清洗字符 | 去 HTML 标签、把 `&` 替换成 `and` |
| tokenizer | 切分成 term | `standard`（按词）、`keyword`（整段不切）、`ik`/`jieba`（中文） |
| token filter | 对 term 再加工 | 小写化 `lowercase`、去停用词 `stop`、词干 `stemmer`、同义词 `synonym` |

- **写入和查询必须用同一 analyzer**，否则「存进去的分词」和「查的时候分词」对不上，搜不到结果——这是最常见排查点。
- **中文分词**：默认 `standard` 会把中文逐字切开，生产常用 **IK 分词器**（`ik_max_word` 建索引尽量细、`ik_smart` 查询尽量粗），版本基线 ES **9.6**（2026-11）；8.19 仍支持到 2027-07。

**⚠️ 常见误区**：① 以为analyzer只在写入时用——查询时同样会分析，两边不一致就查不到；② 对 `keyword` 字段配分词器（keyword 不分词，配了也没用）；③ 中文直接用默认分词导致按字切分、搜索语义差。

**📝 一句话总结**：analyzer = char_filter + tokenizer + token filter 三段式，写入与查询必须用同一分词器，中文要上 IK 这类分词插件。

---

### Q3: mapping 与动态映射是什么？`text` 与 `keyword` 有何区别？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：mapping 定义、dynamic mapping、text/keyword、fields 多字段、字段类型陷阱。

**💡 记忆关键词**：mapping像表结构、动态映射推断、text分词、keyword精确、keyword忽略大小写需normalizer

**答案要点**：
- **mapping 相当于关系库的「表结构/schema」**，定义字段名、类型、是否索引、分词器等。
- **动态映射（dynamic mapping）**：ES 能根据写入的 JSON 自动推断类型，开箱即用但推断可能不准（如把数字字符串推断成 text），生产建议**显式定义关键字段 mapping**，并把 `dynamic` 设为 `strict` 防止脏字段污染。
- **`text` vs `keyword`**：

| 维度 | text | keyword |
|---|---|---|
| 是否分词 | 分词 | 不分词，整值作为一个 term |
| 用途 | 全文检索（正文、描述） | 精确匹配、过滤、排序、聚合（状态、标签、id、分类） |
| 查询方式 | `match` | `term` |
| 聚合排序 | 默认不支持（需 fielddata，慎用） | 原生支持 |
| 多字段 | 可加 `fields: { keyword: { type: keyword, ignore_above: 256 } }` 兼顾分词与精确 | — |

- **常见做法**：一个字段既要用全文搜索又要精确聚合，就定义为主 `text` + 子字段 `.keyword`。

**📝 一句话总结**：mapping 定义字段结构、动态映射自动推断但不精确；`text` 分词用于全文检索、`keyword` 不分词用于精确匹配/过滤/排序/聚合，二者常以多字段形式共存。

---

### Q4: DSL 查询中 `match` / `term` / `bool` / `range` 有什么区别？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：Query DSL、`match` 分析查询、`term` 精确、`bool` 组合、`range` 范围。

**💡 记忆关键词**：match分词查text、term精确查keyword、bool组合must/should/filter/must_not、range范围

**答案要点**：
- **ES 用 JSON 形式的 Query DSL 描述查询**：

| 查询 | 作用 | 是否分析 | 典型字段 |
|---|---|---|---|
| `match` | 全文查询，先把查询串分词再匹配 | 是 | text |
| `term` | 精确匹配单个 term，不分析 | 否 | keyword / 数字 / 布尔 |
| `range` | 范围查询 | 否 | 数字 / 日期 |
| `bool` | 组合多个条件 | — | 任意 |

- `bool` 的四种子句：
  - `must`：必须满足，参与算分（AND）；
  - `should`：应该满足，参与算分（OR，`minimum_should_match` 控制）；
  - `must_not`：必须不满足（NOT，filter context 不算分）；
  - `filter`：必须满足，**不算分且可缓存**（见 Q6）。

```json
{
  "query": {
    "bool": {
      "must": [{ "match": { "title": "手机" } }],
      "filter": [{ "term": { "status.keyword": "on_sale" } },
                 { "range": { "price": { "gte": 1000, "lte": 5000 } } }]
    }
  }
}
```

**🔁 前端类比**：Query DSL 就是你熟悉的「查询构造器」——用一个普通对象描述条件，`bool` 相当于 `AND/OR/NOT` 组合器，`must/should/filter` 对应 `&&`、`||`、纯过滤条件。区别是 ES 会把这个对象发到服务端执行分布式检索并按相关性排序，而不是在浏览器里 `filter`。把它当作「声明式查询 JSON」来记最快。

**⚠️ 常见误区**：① 用 `term` 查 `text` 字段（term 不分析，而 text 存的是分词后的 term，往往匹配不到整句）；② 用 `match` 查 `keyword` 字段（keyword 不分词，match 分析后可能匹配不上大小写等）；③ `filter` 里放希望影响排序的条件（filter 不算分）。

**📝 一句话总结**：`match` 分词查 text、`term` 精确查 keyword、`range` 做范围、`bool` 用 must/should/filter/must_not 组合；字段类型与查询类型要配对。

---

### Q5: ES 的相关性评分（BM25）是怎么算的？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：TF-IDF 演进、词频饱和、逆文档频率、字段长度归一化。

**💡 记忆关键词**：BM25、词频饱和、稀有词权重高、短字段加分、相关性排序

**答案要点**：
- **BM25 是 ES 默认的相关性评分算法，基于 TF-IDF 思想并做了改进**——它评估「查询词与文档的相关程度」，决定搜索结果排序。
- 三大思想：
  - **词频（TF）**：词在文档中出现越多越相关，但 BM25 做了**饱和处理**，出现到一定次数后收益趋缓，避免堆词作弊；
  - **逆文档频率（IDF）**：越稀有的词权重越高（「量子」比「的」更能区分文档）；
  - **字段长度归一化**：同样词频下，短字段（如标题）比长字段（如正文）相关性更高。
- 参数 `k1`（词频饱和度，默认约 1.2）和 `b`（长度归一化程度，默认约 0.75）可调。
- 工程上若对默认排序不满意，可用 `boost` 提权、 `function_score` 自定义，或用 `rescore` 二次打分。

**📝 一句话总结**：BM25 用「词频饱和 + 稀有词高权重（IDF）+ 字段长度归一化」给文档打分排序，是 TF-IDF 的工程改良版，可用 boost/function_score 干预。

---

### Q6: query context 与 filter context 有什么区别？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：算分 vs 不算分、filter 缓存、性能差异、bitset。

**💡 记忆关键词**：query算分、filter只判断、filter可缓存、bitset、无关排序用filter

**答案要点**：
- **query context（查询上下文）**：子句不仅判断「是否匹配」，还要**计算相关性评分 `_score`**，用于排序。
- **filter context（过滤上下文）**：子句只判断「是/否匹配」，**不算分、结果可被缓存为 bitset**，性能更好。
- **使用原则**：凡是「不需要影响排序、只做条件筛选」的（状态、时间范围、分类、权限），一律放进 `filter`（或 `bool.filter` / `constant_score`），可显著提升性能并利用缓存。
- 放在 `must_not` 里的条件也是 filter context，不算分。

| 对比 | query context | filter context |
|---|---|---|
| 是否算分 | 是 | 否 |
| 是否影响排序 | 是 | 否 |
| 结果缓存 | 否 | 是（bitset） |
| 典型位置 | `must` / `should` | `filter` / `must_not` |

**📝 一句话总结**：query context 算分排序、不缓存；filter context 只做是/否判断、不算分且可缓存，凡与排序无关的筛选都应放进 filter。

---

### Q7: ES 聚合（aggregation）分哪几类？bucket 与 metric 各是什么？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：bucket/metric/pipeline 聚合、terms/date_histogram、嵌套聚合。

**💡 记忆关键词**：分桶、指标计算、terms分组、date_histogram时间序列、先桶后指标

**答案要点**：
- **聚合用于对数据做统计分析，类似 SQL 的 GROUP BY + 聚合函数**，三大类：

| 类型 | 作用 | 常见例子 |
|---|---|---|
| bucket（桶） | 按规则把文档分组 | `terms`（按值分组）、`date_histogram`（按时间分桶）、`range` |
| metric（指标） | 对一组文档算统计值 | `avg` / `sum` / `max` / `min` / `stats` / `cardinality`（去重计数） |
| pipeline（管道） | 基于其他聚合结果再计算 | `derivative` / `moving_avg` |

- **bucket 可嵌套 metric**：先分桶再对每桶算指标，如「按城市分桶 → 每桶算平均房价」。
- 注意 `terms` 聚合默认基于 **keyword/doc_values** 字段；对 `text` 直接聚合会因 fielddata 开销大而报错或不推荐。

```json
{
  "aggs": {
    "by_city": {
      "terms": { "field": "city.keyword", "size": 10 },
      "aggs": { "avg_price": { "avg": { "field": "price" } } }
    }
  }
}
```

**📝 一句话总结**：聚合分 bucket（分组）、metric（算指标）、pipeline（再加工）三类，典型用法是先 `terms`/`date_histogram` 分桶、再在桶内算 `avg`/`sum` 等指标。

---

### Q8: ES 的分片（shard）与副本（replica）有什么作用？如何规划？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：primary/replica shard、水平拆分、高可用与吞吐、分片数规划。

**💡 记忆关键词**：主分片定数不可改、副本可扩、分片水平拆、副本高可用+读扩展、分片过多开销大

**答案要点**：
- **分片（shard）是索引的水平切分单元，每个 shard 是一个独立的 Lucene 实例**：
  - **primary shard（主分片）**：数据写入的分片，**数量在创建索引时确定后不可直接修改**（要重建索引）；
  - **replica shard（副本分片）**：主分片的拷贝，提供**高可用**（主挂了副本可提拔）与**读吞吐**（读请求可分摊到副本），数量可动态调整。
- **规划要点**：
  - 分片数决定索引能水平扩展的上限，太小会限制容量、太大会带来额外的文件句柄/内存/跨分片合并开销；
  - 单个分片建议控制在合理大小（经验上几十 GB 量级），按数据总量估算主分片数；
  - 副本至少 1 以保证高可用，读压力大可加副本；
  - 分片分布在不同节点，节点数要能容纳分片。

**📝 一句话总结**：主分片负责水平拆分且创建后不可改，副本提供高可用与读扩展且可动态调整；分片数按数据量和单分片大小规划，过多过少都有代价。

---

### Q9: 为什么说 ES 是「近实时」的？refresh / flush / translog 是什么关系？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：near real-time、refresh 透明搜索、translog 持久化、flush 落盘。

**💡 记忆关键词**：近实时非实时、refresh 1秒可见、translog防丢、flush清translog、写先内存后落盘

**答案要点**：
- **ES 是近实时（NRT）：写入后不是立即可搜，默认约 1 秒（refresh_interval）后才可见**，不是严格实时，更不是事务系统。
- **写入链路**：`写请求 → 内存 buffer（同时写 translog）→ refresh → 生成 segment 可被搜索 → flush（segment 落盘 + 清 translog）`。
- 三个概念：

| 概念 | 作用 |
|---|---|
| refresh | 把内存 buffer 刷成新 segment，使其**可被搜索**；默认每秒自动执行，可手动 `?refresh=true`（有性能成本） |
| translog | 事务日志，先写它保证**宕机不丢数据**；数据落盘前的安全网 |
| flush | 把 segment 落盘并清空 translog，是持久化动作，触发条件包括 translog 达到阈值/定时 |

- 为什么不能实时可搜：每秒 refresh 而不是每次写都刷 segment，是为了把大量小 segment 合并、提升写入吞吐——这是 NRT 的主动取舍。

**⚠️ 常见误区**：① 以为写完立刻能搜到——默认有 ~1s 延迟，测试里要 refresh 或等待；② 把 translog 当成查询来源——它只用于恢复，不参与搜索；③ 每次写入都强制 refresh 导致性能骤降。

**📝 一句话总结**：ES 写入先落内存 buffer + translog，refresh（约每秒）后才可搜所以叫近实时，flush 负责把 segment 落盘并清 translog 保证持久化。

---

### Q10: 深度分页怎么处理？`from/size` 有什么限制？`search_after` 与 `scroll` 怎么选？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：from+size 深分页代价、index.max_result_window、search_after、scroll/PIT。

**💡 记忆关键词**：默认1万条上限、深分页内存爆炸、search_after游标、scroll快照遍历、排序值做书签

**答案要点**：
- **`from + size` 的限制**：ES 默认 `index.max_result_window = 10000`，即 `from + size` 不能超过 1 万；更深分页时每个分片要取回并排序 `from+size` 条再全局归并，**内存和 CPU 开销随页码线性暴涨**。
- **替代方案**：

| 方案 | 原理 | 适用 |
|---|---|---|
| `search_after` | 用上一页最后一条的排序值作「书签」从下一页继续，配合 `PIT`（point in time）保证一致性视图 | 用户交互式翻页（跳到下一页/上一页） |
| `scroll` | 对搜索结果做快照游标，逐批遍历 | 大批量导出/全量扫描（非交互） |
| PIT + search_after | 官方更推荐，避免 scroll 上下文资源占用 | 现代深分页首选 |

- `search_after` 要求有**稳定且唯一的排序键**（通常加 `_id` 作 tiebreaker），否则翻页可能重复/漏数据。
- 注意 `scroll` 会持有资源快照，用完要及时清理；ES 7.x+ 更推荐 PIT + `search_after`。

**⚠️ 常见误区**：① 把 `from/size` 当 MySQL LIMIT 随意翻到很深的页，结果被 1 万上限拦住或性能崩溃；② `search_after` 只用非唯一字段排序导致翻页数据重复；③ scroll 用完不释放，堆积大量上下文。

**📝 一句话总结**：`from+size` 深分页受 1 万上限且代价高，交互翻页用 `search_after` + PIT（配稳定排序键），全量遍历用 scroll/快照游标并及时释放。

---

### Q11: 如何用索引别名（alias）实现零停机重建索引？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：alias 别名、reindex、mapping 变更、原子切换、零停机。

**💡 记忆关键词**：别名指向真实索引、改mapping先建新索引、reindex导数据、alias原子切换、应用无感

**答案要点**：
- **问题背景**：ES 的字段类型/mapping 一旦确定**不能直接修改**，需要重建索引；直接改名会让应用中断。
- **别名方案**：应用始终通过**别名**（如 `products`）读写，别名指向带版本号的真实索引（`products_v1`）。
- **步骤**：
  1. 新建 `products_v2`，设置好新的 mapping/分词器；
  2. 用 `_reindex` 把 `products_v1` 数据迁移到 `v2`（迁移期间 `v1` 仍在服务）；
  3. 增量数据用**双写**或再次 reindex 补齐（切换窗口内的数据）；
  4. 用 `_aliases` API **原子地**把别名从 `v1` 切到 `v2`（remove + add 在一个请求里原子完成）；
  5. 保留 `v1` 一段时间以便回滚。
- **收益**：切换对应用透明、零停机，出问题可快速把别名切回旧索引。

**📝 一句话总结**：应用读写别名、别名指向带版本号的真实索引，改 mapping 时先建新索引 + reindex + 补增量，再用 aliases API 原子切换别名，实现零停机且可回滚。

---

### Q12: ES 与数据库双写一致性如何处理？有哪些方案？

**难度**：⭐⭐⭐⭐ | **频率**：🔥 高频

**考点**：双写不一致、异步消息队列、CDC/binlog、重试补偿、最终一致。

**💡 记忆关键词**：别双写强一致、以DB为准、MQ异步、CDC订阅binlog、失败重试+对账、接受最终一致

**答案要点**：
- **结论**：ES 不是事务系统，**无法与数据库做到强一致**，工程目标是「最终一致」，尽量避免「先写 DB 再写 ES」的同步双写（第二步失败就不一致，且拖慢主流程）。
- **常见方案对比**：

| 方案 | 做法 | 优点 | 缺点 |
|---|---|---|---|
| 同步双写 | 一个请求里写 DB 再写 ES | 简单、延迟低 | 耦合、ES 失败导致主流程失败、不一致风险高 |
| 异步 MQ | 写 DB 后发消息，消费者写 ES | 解耦、可重试 | 消息丢失/重复需处理，有短暂延迟 |
| **CDC（订阅 binlog）** | 用 Canal/Debezium 订阅 DB binlog 同步到 ES | 对业务无侵入、顺序性较好 | 引入组件、运维复杂 |
| 定时对账/全量重建 | 定期扫描 DB 修正 ES | 兜底修数据 | 非实时，只做补偿 |

- **落地要点**：以数据库为**唯一真源**；消费端做**幂等**（用版本号/`updated_at` 防止旧数据覆盖新数据）；失败进入**重试队列 + 告警**；定期检查数据一致性并支持按别名重建。
- **对照本仓库**：`apps/backend/internal/knowledge/` 的 RAG 知识库在入库时构建索引，可类比「文档写入与索引构建的同步/异步取舍」——索引与源数据的一致性思路是相通的。

**⚠️ 常见误区**：① 声称「双写能保证强一致」——ES 无分布式事务，只能最终一致；② MQ 消费不幂等，乱序消息把新数据覆盖成旧数据；③ 只写成功路径，没有失败重试与对账兜底。

**📝 一句话总结**：ES 与 DB 做不到强一致，目标是最终一致；避免同步双写，优先 MQ 异步或 CDC 订阅 binlog，配合幂等、版本控制、重试与对账兜底，以 DB 为真源。

---

### Q13: ES 与数据库全文检索如何选型？

**难度**：⭐⭐⭐ | **频率**：📌 常考

**考点**：ES vs DB 全文检索对比、like 的局限、复杂度与成本、混合架构。

**💡 记忆关键词**：少量like用DB、海量多字段复杂搜索用ES、相关性与聚合、成本与一致性取舍

**答案要点**：
- **选型对比表**：

| 维度 | 数据库全文检索（如 MySQL LIKE / 全文索引） | Elasticsearch |
|---|---|---|
| 数据规模 | 小到中等 | 海量（千万/亿级） |
| 查询能力 | `LIKE '%x%'` 无法用索引、全表扫；全文索引功能有限 | 倒排索引、多字段、复杂 bool、模糊/短语/高亮 |
| 相关性排序 | 弱，基本按匹配/时间 | BM25 相关性算分、boost、function_score |
| 聚合分析 | GROUP BY，复杂分析吃力 | 强大的 bucket/metric/pipeline 聚合 |
| 分词/中文 | 需插件、能力弱 | IK 等成熟分词生态 |
| 一致性 | 与业务数据天然强一致 | 最终一致，需同步链路 |
| 运维成本 | 低（已有 DB） | 高（独立集群、调优、扩容） |
| 延迟 | 小数据量够快 | 近实时（~1s） |

- **决策建议**：数据量小、查询简单、要求强一致 → 直接用数据库 `LIKE`/全文索引，别引入 ES；海量数据、多条件组合搜索、需要相关性排序/高亮/聚合分析 → ES；实践中常**混合**：DB 存业务真源，ES 负责搜索，通过 Q12 的同步方案保持一致。
- 补充：MongoDB 也自带简单文本索引，但全文检索能力仍远弱于 ES（见 5-20）。

**📝 一句话总结**：小数据简单搜索用数据库 LIKE/全文索引即可，海量多字段、要相关性与聚合分析才上 ES，并接受它带来的最终一致与运维成本。

---

### Q14: ES 的许可证变更与 OpenSearch 分支是怎么回事？（面试加分）

**难度**：⭐⭐⭐ | **频率**：📖 了解

**考点**：ELK 许可证变更、SSPL/Elastic License、AWS fork OpenSearch、人才市场事实。

**💡 记忆关键词**：2021许可证变更、不再Apache、SSPL/Elastic License、AWS分叉OpenSearch、生态分裂

**答案要点**：
- **背景**：Elastic 从 **2021 年起**改变开源策略，核心代码不再使用 Apache 2.0，改用 **SSPL / Elastic License** 等限制云厂商直接托管的许可，商业授权收紧。
- **OpenSearch 分支**：AWS 随即 **fork 了当时的开源版本，创立 OpenSearch**（Apache 2.0），并牵头后续演进，形成「Elasticsearch ↔ OpenSearch」两大生态并行的局面。
- **版本与兼容**：两者在早期 API 大体兼容，后续逐步分化，客户端、插件、特性需要按版本核对；ES 9.6（2026-11）与 OpenSearch 各自演进，8.19 仍支持到 2027-07。
- **面试加分点**：这不只是技术话题，也是**人才与用工市场事实**——不少公司（尤其云厂商与受许可影响的团队）转向 OpenSearch，岗位 JD 会写「ES/OpenSearch」；面试时能说清「为什么有两个相似产品」「许可证对选型的影响」，体现你关注工程与商业现实，而非只会背 API。

**📝 一句话总结**：2021 年 ES 变更许可证（SSPL/Elastic License），AWS fork 出 Apache 2.0 的 OpenSearch，形成双生态；面试点出许可与用工市场影响是加分项。

---

### Q15: Go 如何操作 ES？go-elasticsearch 客户端有哪些要点？

**难度**：⭐⭐⭐⭐ | **频率**：📌 常考

**考点**：github.com/elastic/go-elasticsearch/v9、esutil.JSONReader、请求/响应处理、连接池。

**💡 记忆关键词**：go-elasticsearch/v9、官方客户端、esutil、BuildResponse、body用json、context超时

**答案要点**：
- 使用官方客户端 **`github.com/elastic/go-elasticsearch/v9`（当前主线，与 ES 9.x 对应）**；老项目可能是 v7/v8，导入路径要对齐服务端版本。
- **要点**：
  1. `elasticsearch.NewClient()` 创建客户端并复用（自带连接池、线程安全），配置 `Addresses` / 重试 / 超时；
  2. 请求 body 用 `strings.NewReader`/`esutil.JSONReader` 传 JSON，避免手工拼字符串；
  3. 响应必须用 `res.Body.Close()` 关闭，并用 `esutil.BulkIndexer` 做批量写入；
  4. 每个请求传 `context` 并设超时；
  5. 解析响应用 `json.Decoder` 到具体 struct（避免宽泛类型），错误响应单独判断 `res.IsError()`。

```go
es, err := elasticsearch.NewClient(elasticsearch.Config{
    Addresses: []string{"http://localhost:9200"},
})
if err != nil { /* handle */ }

ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

res, err := es.Search(
    es.Search.WithContext(ctx),
    es.Search.WithIndex("products"),
    es.Search.WithBody(strings.NewReader(`{"query":{"match":{"title":"手机"}}}`)),
)
if err != nil { /* handle */ }
defer res.Body.Close()
```

- **BulkIndexer**：大批量写入用 `esutil.NewBulkIndexer`，内部做批次攒批与并发，避免逐条请求。
- **代码风格**：用具体 struct 承接 `_source`，避免 `map[string]any` 这类宽泛类型承载关键业务数据（这与本仓库「避免 `any`、优先明确类型」的规范一致；Go 中如需占位用 `interface{}` 并配合类型收窄）。

**📝 一句话总结**：Go 用 `go-elasticsearch/v9` 官方客户端，单例复用配超时与重试，请求体用 JSON Reader、响应及时关闭并结构化解析，批量写入用 BulkIndexer。

## ✅ 自测清单（答不出就回去看对应题）

- [ ] 能脱离资料讲清本篇「核心考点」中的每一条
- [ ] 能手写/口述至少 2 道 🔥 高频题的最小实现
- [ ] 能结合自己的项目讲出 1 个坑或 1 次调优

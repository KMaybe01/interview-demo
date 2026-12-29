# FMS-UI — 企业级融合管理系统 - 项目技术分析报告

---

## 项目概述

### 一、项目背景

在企业级网元管理场景中，运维工程师需要对海量 **Small Cell（小基站）、FMS 主控、AeMS 集群、GW 网关、HgNB GW、FIS/FISP 代理、FFS 文件服务** 等多种网元设备进行统一监控和管理。本项目构建了一个**企业级融合管理系统前端**，通过 Web 界面实现多类型网元设备的统一管理、配置下发、固件升级、告警监控、日志审计和安全管控。

### 二、核心定位

| 属性 | 说明 |
|------|------|
| **项目名称** | FMS-UI (Fusion Management System UI)，`package.json` 版本 `22.0.0` |
| **产品定位** | 企业级融合网元管理中枢前端 |
| **目标用户** | 网络运维工程师、系统管理员、安全审计人员 |
| **部署环境** | Docker 多阶段构建（`oven/bun:1.5.0`）→ K8s/OpenShift 集群（内网部署） |
| **访问方式** | 浏览器访问，Hash 路由（`provideRouter(routes, withHashLocation())`） |
| **基础路径** | 生产 `/fms/fms-ui/`，开发 `/dev/fms-ui/`（`angular.json`） |
| **包管理器** | bun `1.5.0`（`packageManager: "bun@1.5.0"`） |

### 三、核心功能模块

顶级菜单由 `src/app/routes/routes.ts` 定义，共 **9 个功能分组**（`dashboard`、`fms`、`aems`、`scm`、`gw`、`hgnbgw`、`fism`、`fisp`、`ffs`），其中 `data.acl` 为页面权限字符串数组。

```mermaid
flowchart TB
    subgraph System["FMS-UI 企业级融合管理系统"]
        subgraph TopModules["核心功能分组"]
            M1["Dashboard<br/>dashboard"]
            M2["SCM<br/>/scm"]
            M3["AeMS<br/>/aems"]
            M4["FMS<br/>/fms"]
            M5["GW<br/>/gw"]
        end
        Shell["路由壳 LayoutComponent（SlaveGuard + UserGuard）<br/>canActivateChild: [RedirectGuard] → ACL 按 data.acl 展开 ro/rw 校验"]
        subgraph OtherModules["其余功能分组"]
            M6["hgnbgw（HgNB GW）"]
            M7["fism（FIS）"]
            M8["fisp（FIS Proxy）"]
            M9["ffs（FFS）"]
        end
        M1 --> Shell
        M2 --> Shell
        M3 --> Shell
        M4 --> Shell
        M5 --> Shell
        Shell --> M6
        Shell --> M7
        Shell --> M8
        Shell --> M9
    end
```

#### 模块 1：仪表盘（dashboard，`routes/dashboard/`）

| 功能 | 说明 | 代码位置 |
|------|------|----------|
| 告警饼图 | ECharts 饼图展示告警分布 | `routes/dashboard/alarm-pie/` |
| 设备统计 | ECharts 柱状/折线统计 | `routes/dashboard/statistic/` |
| OSM 地图 | OpenLayers + `ol-mapbox-style`，服务端 BBOX 裁剪 + `Cluster` 聚合，点击弹出基本信息/邻区/操作菜单 | `routes/dashboard/osm-map/` |
| 集群拓扑 | `nz-list` / `nz-descriptions` / `nz-card` 展示集群与站点主备、DB 状态（非 G6） | `routes/dashboard/topology/` |

#### 模块 2：SCM 基站管理（cell-manage，`routes/cell-manage/`）⭐核心模块

| 功能 | 说明 |
|------|------|
| 网元列表 | Active List（`active-list/`），含 RSSI 图表、地图点位操作等 |
| 网元分组 | `cell-group/`，含增删分组与文件导入 MAC 列表 |
| 网元型号 | `cell-model/`：固件、告警适配、RF 接口、重启参数、TPM 表、UI 参数、移动性配置 |
| 告警管理 | `alarm/`：活跃告警、历史告警、告警确认 |
| ODF 文件管理 | `file-manage/`：ODF 上传/查看、预检（CSON/GW/5G）、实施与结果 |
| 批量操作 | `bulk-operate/`：任务管理、执行结果、模板管理；升级、重启、恢复出厂、频段选择、CSON 重置 |
| 配置管理 | `cell-config/`：文件服务器配置、5G 邻区配置 |
| Profile 管理 | `cell-profile/`：Profile 文件与参数管理、任务下发 |
| 报表管理 | `cell-report/`：阈值告警报表、重复 ECGI、邻区信息报表 |
| Provision 管理 | `provision/`：预配置列表、同步、自动映射 |
| 重启 / Serving | `reboot/` 待重启参数列表、`serving/` 服务小区信息 |

#### 模块 3：AeMS 集群管理（aems-manage，`routes/aems-manage/`）

| 功能 | 说明 |
|------|------|
| 集群列表 | `aems-manage/routes.ts` 下集群相关页面多集群管理、GTM 切换 |
| 系统/容量配置 | `aems-config/`：全局配置、GPS 偏移、IOP 库存、告警存储容量、再平衡 |
| 数据同步 | `data-compensation/`：数据补偿管理、新增数据补偿 |
| 告警管理 | `alarm-list/`：活跃/历史/确认告警、Support 告警，使用 `clusterIpResolver` |

#### 模块 4：FMS 主控管理（fms-manage，`routes/fms-manage/`）

| 功能 | 说明 |
|------|------|
| 拓扑与告警 | `fms-topology/`、`alarm/`：活跃/历史告警、SNMP 配置（FMS/SCM） |
| 系统配置 | `fms-config/`：系统设置、日志级别、容量限制、北向接口、LDAP 集成 |
| 日志与用户 | `fms-log/` 事件/安全日志、`users/` 用户账号与权限组管理 |
| Pulsar 监控 | `fms-pulsar/` 消息队列状态检测（3 秒轮询） |

#### 模块 5：GW 网关管理（gw-manage，`routes/gw-manage/`）

| 功能 | 说明 |
|------|------|
| 网关列表与参数 | `gw-list/`：MME 池、TAI、备份、MME、HENB、SCTP、CLI 参数配置 |
| 拓扑视图 | `topology/`：基于 `@antv/g6` v4 的网关拓扑图（含 Tooltip、拖拽） |
| 日志级别 / 主备切换 | `gw-config/`：动态日志级别、主备切换 |
| DSCP / 事件日志 | `gw-dscp/` 全局 DSCP 策略、`gw-log/` 网关事件日志 |

#### 模块 6：HgNB GW 管理（hgnbgw，`routes/hgnbgw/`）

| 功能 | 说明 |
|------|------|
| 网关列表与配置 | `list/`：列表、日志、配置（AMF/Logical/SCTP/TAI Dynamic/TNLA），含 Monaco YAML 差异编辑、动态字段表单 |
| 事件日志 | `log/`：HgNB GW 事件日志查询 |

#### 模块 7-9：FIS 代理 / FISP 代理 / FFS 文件管理

| 模块 | 路由前缀 | 功能 |
|------|----------|------|
| FIS 管理 | `/fism` | `fis-manage/`：FIS 列表、详情（配置/基站视图） |
| FIS Proxy 管理 | `/fisp` | `fis-proxy/`：FIS Proxy 列表、ConfigMap 概览/拓扑（ECharts `TreeChart`） |
| FFS 文件管理 | `/ffs` | `ffs-manage/`：FFS 列表、文件同步结果查询 |

---

## 一、系统架构设计

### 1.1 四层分层架构

| 层级 | 技术选型 | 关键版本（`package.json`） |
|------|----------|----------------------------|
| 框架 | Angular（Standalone 默认 + Signals + Zoneless `polyfills: []` + 声明式控制流） | `^22.3.4`（22.3.4），CLI/Build `^22.3.2` |
| 语言 | TypeScript，`target: ES2022`，`strict` + `strictTemplates` | `~6.0.3` |
| UI | Ng-Zorro + `@axyom-ui`（acl / form / table / theme） | `ng-zorro-antd ^22.2.1`、`@axyom-ui/form ^22.0.1`、`table 21.1.3`、`acl/theme 21.0.0` |
| 图表 | ECharts（按需 `echarts.use`）+ `@antv/g6` | `echarts ^6.1.0`、`ngx-echarts ^22.0.0`、`@antv/g6 ^4.8.25` |
| 地图 | OpenLayers + Mapbox Style | `ol ^10.11.0`、`ol-mapbox-style ^13.11.0` |
| 编辑器 | Monaco Editor（Worker 独立打包） | `monaco-editor ^0.56.0` |
| 状态管理 | Angular Signals + RxJS + `@axyom-ui/acl` | RxJS `~7.8.2` |
| 路由 | Hash 策略 + `loadComponent` / `loadChildren` 懒加载 | `@angular/router ^22.3.4` |
| 样式 | Less + CSS 变量（全局 `src/styles.less`，无 BEM 强制约束） | 41 个 `.less` 文件 |
| 构建/测试 | `@angular/build:application`、`@angular/build:unit-test`（Vitest + jsdom）、ESLint、Prettier、Husky | Vitest `^4.1.12`、jsdom `^28.1.0`、ESLint `^9.39.5`、Prettier `^3.10.3` |

### 1.2 分层架构设计

```mermaid
flowchart TB
    subgraph PageLayer["表现层 (Page Layer)"]
        P1["Dashboard │ SCM │ AeMS │ FMS │ GW │ HgNB GW │ FIS │ FISP │ FFS"]
        P2["173 个路由组件，全部 Standalone，通过 loadComponent / loadChildren 懒加载"]
    end
    subgraph ShareLayer["共享组件层 (Share Layer)"]
        S1["CardComponent │ ButtonGroupComponent │ SearchCardComponent │ FormGroupComponent"]
        S2["SimplePaginationComponent │ TabCardComponent │ TaskFilterComponent │ ... 共 12 个"]
        S3["share/common/page.ts: Pagination&lt;T&gt;；share/form/mac-unit: MacUnitComponent"]
    end
    subgraph CoreLayer["布局与核心基础设施层 (Layout / Core Layer)"]
        C1["LayoutComponent │ SidebarComponent │ HeaderComponent"]
        C2["AuthService │ MenuService │ LoadingService │ ThemeService │ StorageService"]
        C3["SlaveGuard │ UserGuard │ RedirectGuard │ clusterIpResolver │ gwConfigResolver"]
        C4["authInterceptor │ loadingInterceptor │ AppInitializerProvider"]
    end
    subgraph ApiLayer["API 服务层 (API Layer)"]
        A1["src/app/api/: 58 个 BaseApi 服务 + 55 个 DTO（另有 2 个路由内 BaseApi 服务）"]
        A2["@BaseUrl / @GET / @POST / @PUT / @DELETE / @PATCH / @PATH / @QUERY / @BODY"]
        A3["@PAYLOAD / @PAGE，共 303 处 HTTP 方法装饰器"]
    end
    PageLayer --> ShareLayer --> CoreLayer --> ApiLayer
```

`src/app/app.config.ts` 提供全局依赖：`AppInitializerProvider`、`provideHttpClient(withInterceptors([authInterceptor, loadingInterceptor]))`、`NZ_I18N = en_US`、`NZ_CONFIG`（`message.nzTop: 100`、`theme.primaryColor: '#1890ff'`）、`provideNzDateFnsAdapter()`、`provideEchartsCore({ echarts })`、`provideAxyomTableConfig(...)`、`provideAxyomFormConfig(...)`、`provideRouter(routes, withHashLocation())`。

### 1.3 项目规模统计

| 维度 | 数量 | 说明 |
|------|------|------|
| 功能模块 | 9 个 | dashboard / scm / aems / fms / gw / hgnbgw / fism / fisp / ffs |
| 组件总数 | **195** 个 `*.component.ts` | `routes/` 下 173、`share/component/` 12、`share/form/mac-unit/` 1、`layout/` 6、`pages/` 2、`app.component.ts` 1 |
| 路由文件 | **34** 个 `routes.ts`、**144** 条 `path:` | 9 个顶级分组、48 处 `data.menu: true` 菜单节点 |
| 共享组件 | **12** 个（`share/component/index.ts` 导出） | + 1 个自定义表单单元 `MacUnitComponent` |
| API 服务 | **58** 个 `src/app/api/**/*.service.ts` | 另 1 个 `fms/hgnbgw-cluster.api.ts`、2 个 `routes/hgnbgw/` 内 `BaseApi`，共 60 个 `extends BaseApi` 类 |
| HTTP 方法装饰器 | **303** 处 | `src/app/api/` 289 处 + 路由内服务 14 处 |
| DTO 模型 | **55** 个 `*.dto.ts` | 另有 `hgnbgw/models/*.model.ts` 5 个及 schema 文件 |
| 单元测试 | **23** 个 `*.spec.ts` / **235** 个用例 | Vitest + `@angular/build:unit-test`，主要覆盖 `hgnbgw` 配置与 `share/utils` |

API 服务按后端权限模块划分（`src/app/api/readme.md`）：`scm 29`、`fms 10`、`gw 5`、`aems 3`、`common 3`、`dashboard 2`、`fis 2`、`fis-proxy 2`、`ffs 1`、`log 1`，另 `fms/hgnbgw-cluster.api.ts` 1 个。

### 1.4 核心数据结构

网元列表 DTO（`src/app/api/scm/list/ne-operation.dto.ts`）：

```typescript
export interface NeList {
  id: string;
  identity: string;
  mac: string;
  modelName: string;
  clusterName: string;
  aeMSIp: string;
  ip: string;
  location: string;
  onlineStartTime: Date;
  onlineStatus: string;
  type: string;
}
```

主/从实例信息（`src/app/api/common/common.dto.ts`）：

```typescript
export interface FmsGeo {
  role: string;
  fmsMasterIp: string;
}
```

菜单与权限（`src/app/core/service/menu.service.ts`）：`Menu` 由路由 `data` 生成，`getAclRole()` 将页面权限（如 `fms topology`）展开为后端角色权限 `['fms topology ro', 'fms topology rw']`；`ACLService` 保存登录时返回的 `permissions` 小写名称。

分页状态（`src/app/share/common/page.ts`）：`AxyomPage`（`@axyom-ui/table`）管理 `pageIndex` / `pageSize` / `total`，配合 `signal<T[]>` 的 `rows` 与 `selected`。

### 1.5 数据流全链路

```mermaid
flowchart TD
    U["用户操作"] --> C["Component（Signals / CardAction.fun）<br/>signal() 存状态 → computed() 派生视图 → @if/@for 渲染"]
    C -->|"inject(Service)"| S["Service（Pagination&lt;T&gt; 子类 / 业务服务）<br/>RxJS pipe: switchMap / mergeMap / tap / finalize / catchError<br/>rows.set() + setTotal() + updateSelected()"]
    S -->|"调用 API 方法"| A["API Service（@axyom-ui/theme BaseApi 代理）<br/>@POST('/search') → 运行时解析装饰器元数据，拼 URL / 绑定参数"]
    A -->|"HttpClient"| I["HTTP 拦截器链：loadingInterceptor（请求级 key）→ authInterceptor（401 / Blob 错误）"]
    I --> B["后端 RESTful API"]
```

首屏数据加载由 `Pagination<T>` 构造函数中的 `afterNextRender()` 驱动，而非 `ngOnInit`；`autoRefresh = false` 的子类自行控制加载时机，避免重复请求。

---

## 二、技术难点深度剖析（12 项）

### 2.1 声明式 API 服务层 — 装饰器驱动的 HTTP 抽象

**解决的问题：** 58 个 API 服务、303 个接口方法如果逐个手写 `HttpClient`，会产生大量重复代码；同时 `src/app/api/readme.md` 要求 API 目录与后端权限模块一一对应。

```typescript
// src/app/api/dashboard/map.service.ts
@Injectable({ providedIn: 'root' })
  @BaseUrl('/fms/topo')
  export class MapService extends BaseApi {
    @POST('/getMarketNameAndInitPoint')
    getMarkets(): Observable<Market[]> { return null as any; }

    @POST('/physical/femto')
    getNeMap(@BODY data: Bound): Observable<NeMapDto[]> { return null as any; }
  }
```

装饰器体系（`@axyom-ui/theme`）：`@BaseUrl` 57 处、`@GET` 139、`@POST` 75、`@PUT` 40、`@DELETE` 30、`@PATCH` 19（HTTP 方法合计 303）、`@QUERY` 118、`@BODY` 117、`@PAGE` 35、`@PATH` 35、`@PAYLOAD` 14。所有端点方法体为 `return null as any;`，运行时由 `BaseApi` 代理解析元数据。个别服务（如 `common/alarm-param.service.ts`）在方法装饰器内内联 `const base_url` 前缀而不使用 `@BaseUrl`。

### 2.2 `Pagination<T>` 分页基类 — 信号驱动的列表抽象

**解决的问题：** 数十个列表页统一分页、选中维护与首屏刷新逻辑。`src/app/share/common/page.ts` 用 `@Directive()` 抽象类实现：

```typescript
@Directive()
  export abstract class Pagination<T = any> {
    protected readonly destroyRef = inject(DestroyRef);
    protected autoRefresh = true;
    readonly page = signal(new AxyomPage({ pageSize: 50 }));
    readonly rows = signal<T[]>([]);
    readonly selected = signal<T[]>([]);
    readonly getId = (row: any) => row.id;

    constructor() {
      afterNextRender(() => { if (this.autoRefresh) this.refresh(); });
    }
    abstract refresh(): void;

    getFirst() { this.page.update((x) => new AxyomPage({ ...x, pageIndex: 0 })); this.refresh(); }
    setTotal(total: number) { this.page.update((x) => new AxyomPage({ ...x, total })); }
    setEmpty() { this.rows.set([]); this.page.update((x) => new AxyomPage({ ...x, pageIndex: 0, total: 0 })); this.selected.set([]); }
    setPage(page: AxyomPage) { this.page.set(page); this.refresh(); }
    updateSelected() { /* 保留仍存在的选中行，无选中时默认选首行 */ }
  }
```

共 58 个文件 `extends Pagination`（含中间抽象基类），其中 23 个子类声明 `protected override autoRefresh = false` 以避免与自身 `ngOnInit` / `effect` 重复请求。`genId()` 工具为缺少 `id` 的小数据量列表生成稳定 `track` 键。

### 2.3 ACL 三级权限体系

**解决的问题：** 同时控制菜单可见性、路由访问、按钮/元素使能状态。

```typescript
// src/app/core/service/menu.service.ts
getAclRole(): string[] {
  return this.acl.map((a) => [`${a} ro`, `${a} rw`]).reduce((a, b) => a.concat(...b), []);
}

private handleAcl(menus: Menu[]) {
  return menus.filter((x) => {
    if (x.children.length > 0) {
      x.children = this.handleAcl(x.children);
      return x.children.length > 0;   // 子节点全部无权限 → 父节点也隐藏
    }
    return x.acl.length > 0 && this.acl.can(x.getAclRole());
  });
}
```

| 层级 | 实现 | 控制粒度 |
|------|------|----------|
| **菜单层** | `MenuService.handleAcl()` 递归过滤 `toMenus(routes)` 结果 | 整个菜单项隐藏/显示 |
| **路由层** | `RedirectGuard`（`canActivateChild`）+ `MenuService.canActivate(url)` | URL 级访问拦截，未授权回 `/dashboard` |
| **模板层** | `@axyom-ui/acl` 的 `*aclIf` 指令、`ButtonGroupComponent` 的 `acl` 字段 | 单个按钮/菜单项显示或禁用 |

实际模板写法（src/app/routes/dashboard/osm-map/operation/operation.component.html:2）：

```html
<ng-container *aclIf="['scm list ro', 'scm list rw']">
  <li nz-menu-item (click)="goto()">Active List</li>
</ng-container>
```

`AuthService.getCurrentUser()` 在每次进入 layout（`UserGuard`）时请求 `GET /fms/user/currentUser` 并执行 `acl.set(res.role.permissions.map(x => x.name.toLowerCase()))` 与 `menuService.updateMenus()`；不做跨调用缓存，避免旧会话权限串用。

### 2.4 精确 Loading 管理 — 请求级粒度追踪

```typescript
// src/app/core/service/loading.service.ts
readonly loadingKeys = signal<ReadonlySet<string>>(new Set());
start(key: string) { /* 不可变更新：new Set(keys).add(key) */ }
stop(key: string)  { /* 不可变更新：复制后 delete */ }
isLoading(key?: string): boolean { return key ? this.loadingKeys().has(key) : false; }

// src/app/core/interceptor/loading.interceptor.ts
const key = `${req.method} ${req.url.split('?')[0]}`;
if (['/auth/v1/login', 'assets'].some((x) => req.url.startsWith(x))) return next(req);
service.start(key);
return next(req).pipe(finalize(() => service.stop(key)));
```

`ButtonGroupComponent.loadingOf(action)` 优先取 `CardAction.loading`（调用方 signal），否则按 `CardAction.key`（通常为 `'GET /fms/...'`）从 `LoadingService` 取状态，实现按钮级精确 Loading。业务侧也可用自定义 key 标记非 HTTP 异步操作。

### 2.5 `MenuService` + 路由驱动的侧边栏

**解决的问题：** 9 个模块、48 个菜单节点需按权限动态渲染，且避免菜单定义与路由漂移。项目**没有静态 `sidebar.ts`**，`toMenus()` 从 `src/app/routes/routes.ts` 递归读取 `data.menu === true` 的节点：

```text
data: { title: 'FMS Management', icon: 'ant-design', menu: true, acl: ['fms'] }
```

- `data.title` 为菜单名（也支持函数以路由参数生成标题）、`data.icon` 为图标、`data.acl` 为页面权限数组；开发模式下 `acl` 为空会打印错误。
- `MenuService.getMenus()` 返回权限过滤后的缓存菜单，`getAllMenus()` 返回深拷贝全量菜单用于权限组配置，`updateMenus()` 在 ACL 变更时重建。
- `SidebarComponent`（`layout/sidebar/`）消费 `MenuService`，并在 `NavigationEnd` 时设置各级菜单的 `opened` 状态（模板支持 3 级）。

### 2.6 函数式拦截器与守卫

```typescript
// src/app/routes.ts
canActivate: [SlaveGuard, UserGuard],
  canActivateChild: [RedirectGuard],
```

- **`SlaveGuard`**（`core/guard/slave.guard.ts`）：请求 `GET /fms/common/getFmsGeoInfo`，仅当 `data.role === 'master'` 放行，否则返回 `UrlTree('/pages/slave')`；首屏失败（`router.navigated === false`）兜底登录页避免白屏。
- **`UserGuard`**（`core/guard/user.guard.ts`）：调用 `AuthService.getCurrentUser()` 写入 ACL / `user` / 菜单，保证 `RedirectGuard` 执行时数据就绪。与 `SlaveGuard` 同属 `canActivate` 数组，Angular 并行执行两者，不依赖数组顺序。
- **`RedirectGuard`**（`core/guard/redirect.guard.ts`）：`state.url == '/dashboard' || menu.canActivate(state.url)`，否则 `/dashboard`。
- **`clusterIpResolver`**（`core/guard/cluster-resolver.ts`）：从 `DashboardService.getClusterToPo()` 过滤 `serviceStatus.includes('online')` 的集群 IP，供 AeMS/SCM 告警页使用。

`authInterceptor`（`core/interceptor/auth.interceptor.ts`）：`401` 时调用 `authService.clearSession()`，并用 `redirectingToLogin` 标志保证并发 401 只跳转一次；`400`/`500` 时若响应为 `Blob` 则用 `FileReader` 解析 JSON 并通过 `DynamicModalService.error` 展示；`unWishCaughtErrList` 中的 URL 直接上抛，`noNeedHandleList` 中的 URL 跳过处理；`status === 0 && ProgressEvent`（SSL 过期等）触发 `window.location.reload()`。详细登录与守卫时序见 `docs/login-flow.md`。

### 2.7 OpenLayers 地图 — 服务端 BBOX 裁剪 + 前端聚合

```typescript
// src/app/routes/dashboard/osm-map/osm-map.component.ts
const extentMap = this.map.getView().calculateExtent(this.map.getSize()),
  bl_coordinate = getBottomLeft(extentMap),
  p1 = toLonLat(bl_coordinate, 'EPSG:900913');
// ... 经纬度边界钳制到 [-180,180] / [-90,90]
this.bound = {
  lefdown: { lefdown_lng: p1[0], lefdown_lat: p1[1] },
  rigup: { rigup_lng: p2[0], rigup_lat: p2[1] }
};
this.updateView();  // → MapService.getNeMap(this.bound) / getMacroMap(this.bound)
```

关键事实：

- **BBOX 裁剪在服务端完成**：`POST /fms/topo/physical/femto` 与 `/fms/topo/physical/macro` 接收 `Bound` 返回视口内点位，前端不缓存全量设备；`moveend` 事件经 `eventSubject` 500ms 防抖后触发 `move()`。
- **聚合**：`getLayerVector()` 在 `zoom < 18` 时使用 `new Cluster({ distance: 50, source: new Vector({ features }) })`；同时服务端字段 `neNumOfSameMarketAndOnlineStatus` / `macroNumOfSameMarket` 用于聚合样式数量展示。
- **交互**：点击点位弹出 `operation/`、`basic-info/`、`neighbors/` 子组件，`operation.component.html` 用 `*aclIf` 区分只读与可写操作。

### 2.8 浏览器直传下载与局部轮询

**文件导出**直接通过浏览器下载（无需后端异步导出轮询）；实现见 `src/app/share/common/download-file.ts`：

```typescript
export function downloadFile(url: string, method = 'GET', data: any = null, filename = '') {
  // GET: 创建隐藏 <a> 并 click()
  // POST: 创建隐藏 <form method="POST"> 附加 hidden input 后 submit()
}
```

被导出接口及下载请求的 Blob 错误由 `authInterceptor` 统一解析。

**定时轮询**仅用于特定实时场景，无全局 60 秒倒计时刷新：

| 场景 | 实现 | 代码位置 |
|------|------|----------|
| RSSI 短周期上传状态 | `interval(1000)` + `mergeMap` + `takeWhile(res === 'uploading', true)` | `routes/cell-manage/active-list/rssi/rssi.component.ts:140` |
| Pulsar 监控 | `merge(of(0), interval(3000))` 立即加载并周期刷新 | `routes/fms-manage/fms-pulsar/fms-pulsar.component.ts` |
| Slave 跳主 | `<nz-countdown>` + `fmsSlaveCountdown.set(Date.now() + 6000)` | `pages/slave/slave.component.ts:24` |

### 2.9 多主题动态切换 — `ThemeService`

6 种主题色，持久化在 `StorageService.theme`（localStorage 前缀 `768ceb83d`），通过 `NzConfigService.set('theme', { primaryColor })` 生效：

```typescript
// src/app/core/service/theme.service.ts
themes: ThemeType[] = [
  { name: 'default', color: '#1890ff' }, { name: 'cyan', color: '#00bcd4' },
  { name: 'teal', color: '#009688' },   { name: 'green', color: '#4caf50' },
  { name: 'gray', color: '#607d8b' },   { name: 'orange', color: '#ff9800' }
];
toggleTheme(theme: string) { /* storage.theme = theme; this.loadTheme(); */ }
loadTheme() {
  const color = this.themes.find((x) => x.name === this.storage.theme);
  this.nzConfigService.set('theme', { primaryColor: color ? color.color : '1890ff' });
}
```

### 2.10 自定义表单单元 `MacUnitComponent`

**解决的问题：** 网元分组需要以列表形式编辑、校验并导入 MAC 地址，标准文本控件无法承载。

```typescript
// src/app/share/form/mac-unit/mac-unit.component.ts
export class MacUnitComponent extends FormBaseUnit<MacUnit, string[]> implements OnInit {
  ngOnInit(): void {
    effect(() => { this.toMacList(this.field()?.().value()); }, { injector: this.injector });
  }
  updateValue() {
    const data = this.macList().filter((x) => x.value != '').map((x) => x.value);
    this.setValue(data);
    this.field()?.().markAsDirty();   // 非文本输入无法用 [formField] 绑定，dirty 需自行同步
  }
}
export class MacUnit extends FormBase<string[]> {
  readonly controlType = 'mac';
  constructor(op: BaseInf<MacUnit>) { super(op); if (this.valid == null) this.valid = macListValid; }
}
```

注册发生在根组件（`src/app/app.component.ts:13-14`）：`formUnitRegistryService.register('mac', MacUnitComponent)`。`macListValid` 校验 MAC 格式与重复项，`beforeUpload`/`uploadMacFile` 支持文件导入去重。账号设置弹窗同样使用 `@axyom-ui/form` 的 `FormModal`（`core/service/user.form.ts`，含 `equalTo`、`notEqualTo`、`patternValidator`）。

### 2.11 全局初始化、懒加载与 SSL 兜底

`AppInitializerProvider`（`core/service/app-initializer.service.ts`）使用 `provideAppInitializer`：

```typescript
export const AppInitializerProvider = provideAppInitializer(() => {
  const initializerFn = ((themeService: ThemeService) => () => themeService.initApp())(inject(ThemeService));
  return initializerFn();
});
```

`ThemeService.initApp()` 仅调用 `loadTheme()`，**不预请求 `currentUser`**：登录页预请求必然 401，slave 节点还会被踢回登录页，因此用户信息延迟到 `UserGuard` 或 `LoginComponent.ngOnInit()` 按需加载。`AppComponent` 注册 `window.addEventListener('error', ...)` 捕获 HTTPS 下 chunk 加载失败（SSL 证书过期）并 `window.location.reload()`。

路由级懒加载：`src/app/routes.ts` 仅 19 行，通过 `loadChildren` 分离 `pages`、layout 与业务路由；业务路由共 104 处 `loadComponent`、23 处 `loadChildren`，全部 Standalone 组件。

### 2.12 图表、拓扑与差异编辑

- **ECharts**：`app.config.ts` 中 `echarts.use([BarChart, LineChart, PieChart, TreeChart, TitleComponent, TooltipComponent, GridComponent, LegendComponent, LabelLayout, CanvasRenderer, DataZoomComponent, UniversalTransition])` 后 `provideEchartsCore({ echarts })`，用于 `alarm-pie`、`statistic`、`active-list/rssi`、`fis-proxy/fis-config-map/fis-topology`。
- **AntV G6（v4）**：仅 `routes/gw-manage/topology/topology.component.ts` 使用 `new G6.Graph` + `new G6.Tooltip`，支持 `drag-canvas`、`drag-node` 与节点悬浮信息；`routes/dashboard/topology/` 使用 ng-zorro 列表/描述组件展示集群拓扑。
- **Monaco 差异编辑**：`share/component/ks-diff-editor/` 与 `routes/hgnbgw/list/show-config/` 使用 `monaco-editor`（Worker 在 `src/main.ts` / `src/monaco.worker.ts` 配置），`ks-diff-editor` 提供 YAML 差异模型、`getLineChanges()` 与前后变更跳转。

---

## 三、设计模式与架构亮点

### 3.1 设计模式应用

| 模式 | 应用场景 | 实现 |
|------|----------|------|
| **代理模式** | API 服务层 | `@axyom-ui/theme` 的 `BaseApi` 在运行时解析装饰器元数据 |
| **模板方法模式** | 分页基类 | `Pagination<T>.refresh()` 由子类实现，`afterNextRender` 统一调度 |
| **策略模式** | 菜单与权限 | 每个路由节点自带 `data.acl`，`MenuService` 统一生成/过滤菜单 |
| **观察者模式** | 跨组件通信 | RxJS `Subject` / Signals |
| **工厂模式** | 表单单元注册 | `FormUnitRegistryService.register('mac', MacUnitComponent)` |
| **单例模式** | 全局服务 | `AuthService`、`MenuService`、`LoadingService`、`ThemeService`（`providedIn: 'root'`） |

### 3.2 状态管理策略

```mermaid
flowchart TB
  Root["状态管理策略"]
  subgraph S1["1. Angular Signals（组件级 - 主要方式）"]
    S1A["signal() / computed() / linkedSignal() / model()<br/>UI 状态、表格数据、分页、派生视图"]
    S1B["实测：193 处 signal(、48 处 effect(、28 处 untracked(<br/>4 处 model(、1 处 linkedSignal("]
  end
  subgraph S2["2. RxJS（异步流）"]
    S2A["Observable / Subject<br/>HTTP 请求、局部轮询、事件流"]
    S2B["实测：54 处 takeUntilDestroyed( 自动取消订阅"]
  end
  subgraph S3["3. @axyom-ui/acl（权限状态）"]
    S3A["ACLService.set() / can()<br/>由 AuthService.getCurrentUser() 更新"]
  end
  subgraph S4["4. 表单状态"]
    S4A["@axyom-ui/form（Signal Forms 风格）<br/>SearchCard、FormModal、自定义 MacUnit"]
    S4B["Reactive Forms：登录页及部分业务弹窗仍有 9 个文件导入 ReactiveFormsModule<br/>两者并存；代码库未使用 @angular/forms/signals"]
  end
  Root --> S1
  Root --> S2
  Root --> S3
  Root --> S4
  S1 --> S1A
  S1 --> S1B
  S2 --> S2A
  S2 --> S2B
  S3 --> S3A
  S4 --> S4A
  S4 --> S4B
```

项目未引入 NgRx / NGXS / MobX。

### 3.3 错误处理体系

`authInterceptor` 统一处理 HTTP 错误：401 清理会话并单次跳转登录页；400/500 解析 Blob 错误或后端 `message` 通知，按 `unWishCaughtErrList` / `noNeedHandleList` 区分是否继续上抛；`handleStatus` 可将特定错误响应转换为 `HttpResponse`；`status === 0 && ProgressEvent` 触发刷新。`SlaveGuard` / `UserGuard` 的首屏错误按 `Router.navigated` 兜底登录页。

### 3.4 数据流设计

**网元操作数据流：**

```mermaid
flowchart TD
    subgraph Init["1. 初始化"]
        I1["lazy-load 路由"] --> I2["Pagination.afterNextRender"] --> I3["refresh()"] --> I4["API"] --> I5["rows.set()/setTotal()/updateSelected()"]
    end
    subgraph Operate["2. 操作"]
        O1["用户点击"] --> O2["CardAction.fun()"] --> O3["loadingInterceptor 以 key 标记 Loading"] --> O4["API"]
    end
    subgraph Feedback["3. 反馈"]
        F1["成功提示 / 失败由 authInterceptor 通知"] --> F2["手动调用 refresh() 更新列表"]
    end
```

**登录与权限初始化：**

```mermaid
flowchart TD
    A["AppInitializerProvider"] --> B["ThemeService.initApp()（仅主题）"]
    B --> C["登录 POST /fms/login"]
    C --> D["AuthService.login()"] --> E["clearSession() + getCurrentUser()"]
    E --> F["ACLService.set() + MenuService.updateMenus() + BroadcastChannel 广播 FMS_LOG_IN"]
    F --> G["进入 layout"]
    G --> H["SlaveGuard（判主/从）"]
    G --> I["UserGuard（getCurrentUser）"]
    H --> J["RedirectGuard（ACL）"]
    I --> J
```

---

## 四、Angular 22 新特性实战应用

### 4.1 Signals 状态管理

`signal()` / `computed()` / `effect()` 是全组件主流状态方案（实测 193 处 `signal(`、48 处 `effect(`、28 处 `untracked(`）。ESLint 配置了 `prefer-signals`、`no-uncalled-signals`、`prefer-signal-model`、`computed-must-return` 及禁止在 `effect()` 中写信号的自定义规则，`effect()` 需显式传入 `injector` 时会触发 `no-restricted-syntax` 并需就地注释说明（如 `MacUnitComponent.ngOnInit`）。

### 4.2 Signal-based 输入输出与 `model()`

实测：`input()` 16 处、`output()` 2 处（`iframe-window.component.ts`、`mme-config.component.ts`）、`model()` 4 处（如 `dashboard/topology/topology.component.ts:34` 的 `readonly cluster = model<string>('all')`）。`SearchCardComponent` 使用 `input.required<FormBase[]>()`、`input.required<AxyomFieldTree>()`、`output<void>()`。

### 4.3 `linkedSignal` 派生状态

`src/app/share/component/search-card/search-card.component.ts:78`：

```typescript
/** 是否展开：点击 unfold/fold 时写入，initCollapse 变化时重置 */
readonly expandForm = linkedSignal(() => this.initCollapse());
```

`initCollapse` 变化时展开状态自动重置；组件通过 `effect` 把展开状态同步到全局折叠字段的 `display` signal，驱动 schema 的 `hidden()` 规则。

### 4.4 声明式控制流与 ACL 指令

实测 216 处 `@if` / `@for` / `@switch`，**0 处 `*ngIf` / `*ngFor` / `*ngSwitch`**；另有 3 处 `*aclIf`（`layout/header/header.component.html`、`routes/dashboard/osm-map/operation/operation.component.html`）。ESLint 开启 `prefer-control-flow` 与 `attributes-order`。

### 4.5 Standalone 默认化

195 个 `@Component`、0 个 `NgModule`；Angular 22 默认 Standalone，仅 `share/component/ks-diff-editor/ks-diff-editor.component.ts:22` 显式写了 `standalone: true`。

### 4.6 `afterNextRender`

`Pagination<T>` 构造函数中通过 `afterNextRender()` 触发首屏 `refresh()`（受 `autoRefresh` 控制），与 `ngOnInit` 解耦；另用于 `ks-diff-editor.component.ts:146` 与 `routes/hgnbgw/list/show-config/show-config.component.ts:50` 的编辑器初始化。

### 4.7 函数式守卫和拦截器

`SlaveGuard` / `UserGuard`（`CanActivateFn`）、`RedirectGuard`（`CanActivateChildFn`）、`clusterIpResolver`（`ResolveFn`）、`authInterceptor` / `loadingInterceptor`（`HttpInterceptorFn`），均使用 `inject()` 函数式注入。

### 4.8 `takeUntilDestroyed` + `DestroyRef`

实测 54 处 `takeUntilDestroyed(`，配合 `DestroyRef` 在组件销毁时自动取消 `interval` / HTTP 订阅。

### 4.9 `BroadcastChannel` 跨标签页同步

`src/app/core/service/auth.service.ts:28`：

```typescript
channel = new BroadcastChannel('fms-channel');
// onmessage 处理 FMS_LOG_OUT → handleLogout()，FMS_LOG_IN → isLogin/user + 导航 /dashboard
login() { /* ... */ this.channel.postMessage({ type: 'FMS_LOG_IN', user: currentUser }); }
logout() { this.channel.postMessage({ type: 'FMS_LOG_OUT' }); this.handleLogout(); }
```

### 4.10 `provideAppInitializer` 与 Zoneless

`angular.json` 中 `polyfills: []` 启用 zoneless 变更检测（Signal 驱动 OnPush）；应用启动使用 `provideAppInitializer()` 替代旧式初始化器。

---

## 五、性能优化策略

### 5.1 构建级优化

`angular.json` 生产配置：`optimization` 开启（scripts/styles/fonts）、`outputHashing: "all"`、初始包预算 warn `2mb` / error `10mb`、单组件样式 warn `20kb` / error `1mb`。`docs/hgnb-gw-angular22-migration.md` 记录构建产物约 `Initial total 2.87 MB / 590.24 kB gzip`。

### 5.2 组件级优化

- Signal 变化自动触发 OnPush 视图更新；`computed()` 缓存派生状态（如 `ButtonGroupComponent.buttons`、`SearchCardComponent.hasInput`/`invalid`）。
- `CardAction` 与 `uploadHandlers = new WeakMap<CardAction, UploadBeforeHandler>()` 保持回调引用稳定，避免 `[nzBeforeUpload]` 每轮变更检测被误判为输入变更。
- 34 个 `routes.ts` 中 104 处 `loadComponent`、23 处 `loadChildren`，按路由懒加载。

### 5.3 数据级优化

| 优化项 | 策略 | 效果 |
|--------|------|------|
| 服务端 BBOX 裁剪 | `move()` 将视口 `Bound` 提交 `POST /fms/topo/physical/*`，仅返回可见点位 | 无需前端缓存/过滤全量设备 |
| 前端聚合 | `zoom < 18` 使用 OpenLayers `Cluster({ distance: 50 })` + 服务端聚合计数 | 降低视口图元数量 |
| `moveend` 防抖 | 地图移动结束 500ms 后才请求 | 避免拖拽期间频繁请求与重绘 |
| 分页缓存 | `provideAxyomTableConfig({ cachePrefix: '768ceb83d.', pageSize: 50, pageSizeOptions: [10,50,100,500,1000], withoutBom: true })` | 统一分页与表格缓存 |

### 5.4 网络级优化

`loadingInterceptor` 跳过 `/auth/v1/login` 与 `assets`，避免无意义状态更新；局部轮询（RSSI 1s、Pulsar 3s）配合 `takeUntilDestroyed` 控制生命周期；`downloadFile` 走浏览器原生下载，不经前端内存缓冲。

### 5.5 按需 ECharts 注册

仅注册使用到的图表与组件（`src/app/app.config.ts:28-41`）：

```typescript
echarts.use([
  TitleComponent, TooltipComponent, GridComponent, LegendComponent,
  BarChart, TreeChart, PieChart, LabelLayout, CanvasRenderer,
  DataZoomComponent, LineChart, UniversalTransition
]);
provideEchartsCore({ echarts });
```

---

## 六、工程化体系

### 6.1 代码质量保障

- **ESLint**（`eslint.config.js`）：flat config + `projectService: true`；Signal 规则 `prefer-signals`、`no-uncalled-signals`、`prefer-signal-model`、`computed-must-return` 为 error；`complexity: 20`、`max-lines: 400`、`max-len` 120/160、`sort-imports`；模板 `prefer-control-flow`、`attributes-order`、`cyclomatic-complexity: 10`。
- **Prettier**（`.prettierrc.js`）：`singleQuote: true`、`printWidth: 120`、`trailingComma: 'none'`、`bracketSameLine: true`、`htmlWhitespaceSensitivity: 'strict'`。
- **Husky + lint-staged**：提交前对 `src/**/*.{html,ts}` 运行 `eslint --fix` + `prettier --write`，对样式/JSON 运行 `prettier --write`。
- **类型检查与测试**：`bun run typecheck` 执行 `tsc -p tsconfig.app.json --noEmit`；`bun run test` 走 `@angular/build:unit-test`（Vitest + jsdom），当前 23 个 spec / 235 个用例。

### 6.2 环境配置

`src/proxy.js`（开发服务器 `bun run start`，端口 4202 + SSL）：

```javascript
const backend = 'https://[172:29:12::2310]';
// /fms/gw-ems → http://localhost:8081（changeOrigin, secure: false）
// /fms, /alarm, /logs, /gw, /openmaptiles → backend（secure: false）
```

### 6.3 多环境构建

| 环境 | 配置文件 | baseHref | 优化 |
|------|----------|----------|------|
| 开发 | `configuration: development` | `/dev/fms-ui/` | `optimization: false`、`sourceMap: true`、`namedChunks: true` |
| 生产 | 默认 `production` | `/fms/fms-ui/` | `optimization`、`outputHashing: "all"` |

`assets` 包含 `@ant-design/icons-angular/src/inline-svg/`、`monaco-editor/min/vs → /assets/monaco/vs`、`src/assets`（`data/osm.json`、`data/version.json`、`font/`、`i18n/`、`img/`）。运行时 i18n 为 `NZ_I18N = en_US`，`src/assets/i18n/{cn,en}.json` 未被代码引用。

### 6.4 Docker 与 CI/CD

`Dockerfile` 为两阶段 bun 镜像（仓库中无 `nginx.conf`）：

```dockerfile
FROM oven/bun:1.5.0 AS build
COPY . /app
WORKDIR /app
RUN bun install && bun run build
FROM oven/bun:1.5.0
COPY --from=build /app/node_modules/ /node_modules/
```

`.gitlab-ci.yml` 使用 `oven/bun:1.5.0`，`before_script` 为 `bun install --frozen-lockfile`，包含 `lint`（`bun run lint:check`）、`build`（`bun run build` + `bun artifacts.js`）、`audit`、`release`（写入 `src/assets/data/version.json`）阶段。

### 6.5 API 开发规范

依据 `src/app/api/readme.md`：目录结构对齐后端权限模块；接口尽量与后端方法同名；不同名时在注释标注后端名称；显式定义返回类型；需数据预处理的源接口方法标记 `private`。已弃用权限：`FISP Alarm RO`。

---

## 七、组件设计亮点

### 7.1 共享组件池（12 个）

`src/app/share/component/index.ts` 导出：

| 组件 | 用途 |
|------|------|
| `CardComponent` | 页面卡片容器，接收 `title` / `action: CardAction[]` 并内含 `ButtonGroupComponent` |
| `ButtonGroupComponent` | 工具栏按钮组，按 `CardAction.key` 关联 Loading、按 `acl` 禁用、拦截 `nzBeforeUpload` |
| `SearchCardComponent` | 可展开搜索卡片，含 `linkedSignal` 展开态、折叠字段 `display` 联动、重置默认值 |
| `FormGroupComponent` | 表单分组容器 |
| `SimplePaginationComponent` | 与 `Pagination<T>` 配合的分页控件 |
| `TabCardComponent` | Tab 卡片布局 |
| `BandSelectionComponent` | 频段选择 |
| `PerceivedSeverityComponent` | 告警严重级别标签 |
| `SupportAlarmComponent` | Support 告警过滤 |
| `TaskFilterComponent` | 任务过滤 |
| `IframeWindowComponent` | 内嵌窗口（`closeWindow = output<void>()`） |
| `KsDiffEditorComponent` | Monaco YAML 差异编辑器（变更计数与跳转） |

### 7.2 编辑器

仅 Monaco 一种：`ks-diff-editor` 服务于 `hgnbgw/list/config/tai-dynamic`、`hgnbgw/list/restore`、`hgnbgw/list/sync`；`hgnbgw/list/show-config` 使用 `monaco.editor.create` 展示配置；Worker 在 `src/main.ts` / `src/monaco.worker.ts` 配置。

### 7.3 批量任务管理

`routes/cell-manage/bulk-operate/` 含 11 个组件：`task-manage/`、`task-manage/execution-result/`、`task-manage/aems-execution-result/`、`task-manage/modal/`（band-selection、factory-reset、reboot、reset-cson、upgrade、upgrade-model-list）、`template-manage/`、`template-manage/bulk-template/`；对应 `api/scm/bulk/{bulk-task,bulk-task-result,bulk-task-template}.*`。

### 7.4 Profile / ODF 文件管理

- Profile：`routes/cell-manage/cell-profile/{profile-list,profile-manage}` 与 `api/scm/profile/{profile-file,profile-param,profile-task}.service.ts`。
- ODF：`routes/cell-manage/file-manage/` 下 `odf-view/`、`pre/`（CSON/GW/5G 预检）、`post/`（实施结果），对应 `api/scm/odf/{v-file,dry-run-record,odf-upload-record}.service.ts`。

### 7.5 账号设置表单

`src/app/core/service/user.form.ts` 的 `getAccountSettingForm(data: User, password: boolean): FormBase<any>[]` 使用 `StringUnit`、`DateExtraUnit`、`SwitchUnit`、`PasswordUnit` 与 `equalTo` / `notEqualTo` / `patternValidator`，由 `DynamicModalService.openModal(new FormModal({...}))` 承载。

---

## 八、面试高频问题（深度版）

### 8.1 架构设计类

#### Q1：请介绍项目的整体架构设计

**答：** 四层架构——API 层（58 个 `@axyom-ui/theme` 装饰器驱动的 `BaseApi` 服务，303 处 HTTP 方法装饰器）→ Core/Layout 层（Auth/Menu/Loading/Theme 服务、三守卫、双拦截器）→ Share 层（12 个共享组件 + `Pagination<T>` + `MacUnitComponent`）→ Routes 层（9 大功能分组、173 个路由组件、34 个 `routes.ts`）。关键点：Angular 22 Standalone + Signals + Zoneless、Hash 路由、ACL 三级权限体系。

#### Q2：ACL 三级权限体系如何实现？

**答：** ① 菜单层：`MenuService.handleAcl()` 递归过滤由路由 `data.menu: true` 生成的菜单树，子节点全无权限时父节点隐藏；② 路由层：`RedirectGuard` 在 `canActivateChild` 中调用 `MenuService.canActivate(url)`，按 `Menu.getAclRole()` 展开的 `ro`/`rw` 权限判定；③ 模板层：`*aclIf="['scm list ro', 'scm list rw']"` 指令及 `ButtonGroupComponent` 的 `acl` 字段。登录时 `AuthService.getCurrentUser()` 将角色权限小写写入 `ACLService` 并刷新菜单。

#### Q3：`Pagination<T>` 分页基类的设计思路？

**答：** `src/app/share/common/page.ts` 用 `@Directive()` 抽象类管理 `AxyomPage` 信号、`rows`、`selected` 与 `getId`，子类只实现 `refresh()` 并调用 `setTotal()` / `updateSelected()`。基类提供 `getFirst()`、`setPage(AxyomPage)`、`setEmpty()`；首次加载由 `afterNextRender()` 驱动（`autoRefresh` 可关闭以防重复请求）。

### 8.2 技术深度类

#### Q4：Loading 状态如何精确追踪？

**答：** `LoadingService.loadingKeys` 是 `signal<ReadonlySet<string>>`，每次 `start`/`stop` 不可变替换 Set。`loadingInterceptor` 以 `` `${method} ${url.split('?')[0]}` `` 为 key，跳过 `/auth/v1/login` 与 `assets`，`finalize` 中停止。`ButtonGroupComponent.loadingOf()` 优先取 `CardAction.loading`，否则按 `CardAction.key` 查询。

#### Q5：为什么 `AppInitializerProvider` 不预加载当前用户？

**答：** 它只用 `provideAppInitializer` 调 `ThemeService.initApp()` 加载主题。登录页预请求 `currentUser` 必然 401，slave 节点还会把页面踢回登录页；因此把 `getCurrentUser()` 放到 `UserGuard`（与 `SlaveGuard` 并行执行），保证进入 layout 及 `RedirectGuard` 前 ACL / 菜单已就绪。详见 `docs/login-flow.md`。

#### Q6：多标签页登录状态如何同步？

**答：** `AuthService` 创建 `BroadcastChannel('fms-channel')`，登录成功广播 `FMS_LOG_IN`（携带 user），登出广播 `FMS_LOG_OUT`；其他标签页在 `onmessage` 中同步 `isLogin` / `user` 并导航到 `/dashboard` 或执行 `handleLogout()`。

#### Q7：地图如何支撑大量网元点位？

**答：** 服务端按视口 `Bound` 裁剪（`POST /fms/topo/physical/femto|macro`），前端不缓存全量设备；`moveend` 500ms 防抖后请求；`zoom < 18` 使用 OpenLayers `Cluster({ distance: 50 })` 聚合，并结合服务端 `neNumOfSameMarketAndOnlineStatus` 等计数渲染聚合样式。

### 8.3 性能优化类

#### Q8：如何保证 58 个 API 服务的一致性？

**答：** 统一继承 `@axyom-ui/theme` 的 `BaseApi`，用 `@BaseUrl` + `@GET/@POST/...` 声明端点、用 `@PATH/@QUERY/@BODY/@PAYLOAD/@PAGE` 绑定参数；`src/app/api/readme.md` 规定目录与后端权限模块对齐、方法命名与返回类型规范；55 个 `*.dto.ts` 提供显式响应类型。

#### Q9：Angular 22 新特性在项目中的应用？

**答：** ① 193 处 `signal(`、48 处 `effect(`、28 处 `untracked(`；② 216 处 `@if/@for/@switch`、0 处 `*ngIf/*ngFor`；③ 195 个 Standalone 组件、0 个 NgModule；④ 16 处 `input(`、2 处 `output(`、4 处 `model(`；⑤ 1 处 `linkedSignal`（`SearchCardComponent`）；⑥ `afterNextRender` 驱动 `Pagination` 首屏加载；⑦ `CanActivateFn` / `HttpInterceptorFn` 函数式守卫与拦截器；⑧ 54 处 `takeUntilDestroyed(`；⑨ `provideAppInitializer` + Zoneless；⑩ `BroadcastChannel` 跨标签页同步。表单方面 `@axyom-ui/form` 与 Reactive Forms 并存（9 个文件仍导入 `ReactiveFormsModule`）。

---

## 九、技术亮点速查表

| # | 亮点 | 关键词 | 代码位置 |
|---|------|--------|----------|
| 1 | 声明式 API 服务 | `BaseApi`、装饰器、55 DTO | `src/app/api/**/*.service.ts`、`src/app/api/readme.md` |
| 2 | ACL 三级权限 | `getAclRole` ro/rw、`*aclIf` | `src/app/core/service/menu.service.ts`、`src/app/core/guard/redirect.guard.ts` |
| 3 | `Pagination<T>` 泛型基类 | 信号驱动、`afterNextRender` | `src/app/share/common/page.ts` |
| 4 | 精确 Loading | `loadingKeys`、HttpInterceptor | `src/app/core/service/loading.service.ts`、`src/app/core/interceptor/loading.interceptor.ts` |
| 5 | OpenLayers 地图 | 服务端 BBOX、`Cluster`、`moveend` 防抖 | `src/app/routes/dashboard/osm-map/osm-map.component.ts`、`src/app/api/dashboard/map.service.ts` |
| 6 | 函数式守卫/拦截器 | `CanActivateFn`、`HttpInterceptorFn` | `src/app/core/guard/`、`src/app/core/interceptor/` |
| 7 | 主/从实例隔离 | `SlaveGuard`、`data.role === 'master'` | `src/app/core/guard/slave.guard.ts`、`src/app/pages/slave/` |
| 8 | 用户信息守卫 | `UserGuard`、`getCurrentUser` | `src/app/core/guard/user.guard.ts`、`src/app/core/service/auth.service.ts` |
| 9 | 路由驱动菜单 | `data.menu / title / icon / acl` | `src/app/routes/routes.ts`、`src/app/core/service/menu.service.ts` |
| 10 | Signal-based I/O | `input()`、`output()`、`model()` | `src/app/share/component/search-card/`、`src/app/routes/dashboard/topology/` |
| 11 | `linkedSignal` 派生状态 | 可写派生、源变化重置 | `src/app/share/component/search-card/search-card.component.ts:78` |
| 12 | 全局主题切换 | 6 主题、`NzConfigService` | `src/app/core/service/theme.service.ts` |
| 13 | AntV G6 网关拓扑 | v4 `new G6.Graph`、Tooltip | `src/app/routes/gw-manage/topology/topology.component.ts` |
| 14 | ECharts 按需注册 | `echarts.use` + `provideEchartsCore` | `src/app/app.config.ts:28-55` |
| 15 | Monaco 差异编辑 | YAML diff、变更跳转 | `src/app/share/component/ks-diff-editor/` |
| 16 | 自定义表单单元 | `FormBaseUnit`、`register('mac', ...)` | `src/app/share/form/mac-unit/`、`src/app/app.component.ts:13-14` |
| 17 | Blob 错误处理 | `FileReader` + `DynamicModalService` | `src/app/core/interceptor/auth.interceptor.ts` |
| 18 | 浏览器直传下载 | `<a>` / 隐藏 `<form>` | `src/app/share/common/download-file.ts` |
| 19 | 批量任务管理 | 任务/模板/执行结果 | `src/app/routes/cell-manage/bulk-operate/` |
| 20 | 跨标签页认证同步 | `BroadcastChannel('fms-channel')` | `src/app/core/service/auth.service.ts:28` |
| 21 | `provideAppInitializer` | 仅初始化主题、Zoneless | `src/app/core/service/app-initializer.service.ts`、`angular.json` |
| 22 | 模块级懒加载 | `loadComponent` / `loadChildren` | `src/app/routes.ts`、`src/app/routes/routes.ts` |

---

*文档更新日期：2026-12-29 | 代码版本：v22.0.0（Angular 22.3.4 / TypeScript 6.0.3 / Ng-Zorro 22.2.1 / bun 1.5.0）*

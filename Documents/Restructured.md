# Discovery 项目整体重构方案

## 1. 重构目标

将 Discovery 设计为一个运行在 Linux 数据库服务器上的服务发现与监控配置协调程序。重构不以保留当前目录和调用方式为目标，而以清晰的业务边界、可预测的命令行为、可测试的核心逻辑和可控的外部副作用为目标。

整体依赖方向为：

```text
命令行入口 → 应用用例 → 领域规则
                  ↓
             接口（端口）
                  ↑
        Linux、文件、N9E、DBA、Telegraf 适配器
```

领域与应用层不直接依赖 Linux 命令、HTTP、INI 文件、N9E 或 Telegraf。外部系统和本机环境通过适配器接入。

## 2. 建议的目标目录

```text
cmd/
  discovery/
    main.go                   # 参数解析、依赖组装、退出码

internal/
  app/                        # 用例与流程编排
    runner.go
    query.go
    update.go
    update_force.go
    delete.go

  domain/                     # 业务模型与纯业务规则
    service.go
    snapshot.go
    change_set.go
    port_selection.go
    reconcile.go

  discovery/                  # 本机服务发现抽象及 Linux 实现
    discoverer.go
    linux/
      listener.go
      process.go
      java.go
      exporter.go

  backend/                    # 监控后端抽象与实现
    backend.go
    n9e/
      backend.go
      client.go
      tenant.go
      port_monitor.go
      service_mount.go
    telegraf/
      backend.go
      dba_client.go
      service_checker.go
      config_generator.go
      service_manager.go

  history/                    # 历史存储抽象与实现
    store.go
    jsonstore/
      store.go

  config/                     # 配置读取、解析、校验
    config.go
    load.go

  platform/
    linux/
      command.go               # 外部命令执行封装
      service.go               # systemd/init.d 服务操作

  logging/
  notify/

configs/
  discovery.ini.example       # 仅含占位值的配置示例

Documents/
  架构说明.md
  Restructured.md
```

这是一种目标边界示意，不要求每个小类型都拆成独立文件。Go 项目不必机械套用某种架构模板；包应围绕稳定职责组织，接口由使用方定义，避免为抽象而抽象。`internal/` 用于限制项目内部实现被其他模块直接导入。

## 3. 目标主流程

```mermaid
flowchart TD
    A[cmd/discovery: 解析命令行] --> B[加载并校验配置]
    B --> C[组装 Discoverer、HistoryStore 和后端]
    C --> D{选择命令用例}

    D -->|query| Q[查询启用后端状态]
    D -->|update| U[发现本机服务]
    D -->|update_force| F[发现本机服务并计算完整期望状态]
    D -->|delete| X[清理 Discovery 管理的资源]

    U --> R[读取历史并计算 ChangeSet]
    F --> R2[生成完整 ChangeSet]
    R --> N[执行启用的后端]
    R2 --> C2[清理旧资源]
    C2 --> N

    N --> N9E[N9E 适配器]
    N --> TG[DBA / Telegraf 适配器]
    N9E --> H[汇总错误并返回结果]
    TG --> H
    Q --> H
    X --> H
    H --> Z[入口设置退出码并结束]
```

### 主流程的职责分配

1. **命令行入口**：解析 `query`、`update`、`update_force`、`delete` 和调试选项；加载配置；创建依赖；调用对应的应用用例；根据结果设置退出码。入口不包含服务发现或后端业务逻辑。
2. **应用用例**：决定当前命令需要哪些步骤、调用哪些接口、是否继续执行其他后端，以及如何汇总错误。
3. **服务发现器**：从 Linux 获取监听端口、进程信息和 Java 服务特征，输出统一快照。发现本身不修复 exporter、不写监控配置、不调用 N9E 或 DBA API。
4. **领域规则**：从快照与历史状态计算服务变更，确定监控端口和哪些资源应被管理。
5. **后端适配器**：把领域变更翻译成对应系统的 API 调用、配置文件操作和服务重启。
6. **历史存储**：保存 Discovery 观察到的服务状态，供后续增量比较使用；使用临时文件加原子替换，避免写入中断造成 JSON 损坏。

## 4. 核心业务模型

建议使用明确的领域类型表达当前发现结果和期望变化，而不是在多个后端间传递含义不明确的 `map[string]int`：

```go
type Service struct {
    PID      int
    Name     string
    Ports    []int
    Category string
}

type Snapshot struct {
    Services []Service
}

type ChangeSet struct {
    Added   []Service
    Changed []Service
    Removed []Service
}
```

实际字段应以项目业务需要为准。端口、服务身份、标签和来源信息应由命名明确的类型表示；跨后端共享业务事实，后端专用字段留在后端包中。领域计算尽可能采用纯函数，输入相同就得到相同结果。

## 5. 用例和后端接口

应用层只依赖它需要的能力。例如：

```go
type Discoverer interface {
    Discover(ctx context.Context) (domain.Snapshot, error)
}

type HistoryStore interface {
    Load(ctx context.Context) (domain.Snapshot, error)
    Save(ctx context.Context, snapshot domain.Snapshot) error
}

type Backend interface {
    Name() string
    Query(ctx context.Context) error
    Apply(ctx context.Context, changes domain.ChangeSet) error
    Delete(ctx context.Context) error
}
```

接口应保持小而贴近调用方。若 N9E 和 Telegraf 的更新能力差别较大，可以拆分 `Queryable`、`Updater`、`Deleter` 等能力接口，避免让只支持某项操作的组件实现无意义方法。

`SwitchOn=n9e|prom|both` 应在启动组装或应用层转换成一个后端列表。`both` 表示两个后端都参与；顺序固定且有文档说明。某个后端失败后是否继续执行另一个后端，应成为明确策略，最后统一返回多错误或聚合错误，不能只记录日志后返回成功。

## 6. 命令语义

| 命令 | 目标行为 | 是否进行本机发现 | 是否产生副作用 |
| --- | --- | --- | --- |
| `query` | 查询启用后端和本机相关状态 | 只在查询内容确实需要快照时执行 | 默认只读；不修复、不写配置 |
| `update` | 将发现结果的新增或变化应用到后端 | 是 | 更新受 Discovery 管理的资源 |
| `update_force` | 按当前完整快照重建受管理资源 | 是 | 先清理受管理状态，再完整应用 |
| `delete` | 删除 Discovery 管理的资源 | 默认否；只有删除定位确实依赖当前快照时才执行 | 清理文件、远端登记或挂载 |

“受 Discovery 管理”必须有可识别边界，例如独立配置文件名、标记或远端标签。删除不能误删人工维护的 Telegraf 配置或 N9E 分支。Exporter 修复应作为明确的修复步骤，而不是隐藏在普通发现流程里；由具体用例决定是否调用。

## 7. 外部副作用边界

### Linux 与进程信息

将监听端口采集、`/proc` 读取、进程命令解析和发行版识别封装在 Linux 适配器中。命令使用参数化调用并检查错误，避免 shell 字符串拼接散布在业务逻辑中。systemd 与 init.d 的选择由服务管理适配器负责。

### N9E

N9E 客户端封装认证、HTTP 超时、请求重试和响应校验。后端负责租户注册、端口监控配置和数据库分支挂载的流程，不把 HTTP 细节泄漏到领域层。

### DBA 与 Telegraf

DBA API 客户端只负责请求和响应；服务连通性检查、标签映射和 Telegraf 配置生成属于可独立测试的组件。配置生成与服务重启分开：先生成并验证内容，再交由服务管理器写入、重启和检查状态。

### 历史文件

JSON 文件是 `HistoryStore` 的一种适配器。读写失败应带有文件操作上下文；保存过程使用原子替换。历史状态用于比较，不应让后端各自维护互不一致的增量算法。

## 8. 配置、错误、日志与通知

- 配置在启动阶段一次性读取和校验，完成后以不可变结构传入应用层；禁止业务包依赖可变全局配置。
- 缺失项、非法值和不支持的 `SwitchOn` 应在启动时失败，并指出配置键名，不输出令牌或密码。
- 所有 I/O 接口接收 `context.Context`，远程请求配置超时。按照项目约定，远程调用首次失败后等待 3 秒重试一次，再失败则返回错误。
- 错误逐层包装并保留原始原因；应用用例汇总后交给入口决定退出码。通知发送失败不应覆盖原始业务错误。
- 日志使用结构化字段标记命令、后端、服务和端口；凭据必须脱敏。

## 9. 测试边界

- **领域测试**：服务去重、端口选择、历史差异和 `ChangeSet`，使用表驱动测试。
- **用例测试**：通过 fake `Discoverer`、`HistoryStore` 和 `Backend` 验证命令步骤、`both` 双后端、失败继续策略与错误汇总。
- **HTTP 客户端测试**：使用 `httptest` 检查认证、请求参数、超时、重试和异常响应。
- **Linux 发现测试**：将命令执行和文件读取抽象出来，以固定样本验证解析逻辑；单元测试不依赖真实主机进程。
- **Telegraf 测试**：独立验证配置生成和配置校验；服务重启通过 fake 服务管理器测试，不在单元测试中操作系统服务。
- **端到端检查**：在隔离环境验证配置、文件权限和外部系统交互，不让常规单元测试访问生产 N9E、DBA 或真实数据库。

## 10. 重构完成后的判断标准

- 入口文件只负责启动和依赖组装；核心包不读取全局变量、不直接调用 shell 或外部 API。
- `query`、`update`、`update_force`、`delete` 的副作用边界清楚，行为由用例代码表达。
- 一份发现快照和变更集供多个后端复用，后端之间不重复扫描主机或重复实现增量规则。
- `SwitchOn=both` 确实执行两个后端，并按明确策略处理部分失败。
- 所有失败会传回入口并影响退出状态；日志和通知不会吞掉错误。
- Linux 命令、历史文件、N9E、DBA 和 Telegraf 都可以通过替身隔离测试。

这套目标架构的核心原则是：**入口组装依赖，用例编排流程，领域表达规则，适配器处理外部世界**。目录划分服务于这个依赖方向；不为追求层数或接口数量而增加抽象。

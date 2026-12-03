# Discovery 整体重构技术计划

> 状态：执行中。本文依据已确认的 `spec.md` FR-1–FR-10、AC-1–AC-13 制定；后端清理实现遵照已确认的专用路径约束和 DBA 旧请求格式。

## 1. 目标与边界

将 Discovery 重构为职责清晰的 Linux 命令行应用：入口负责启动和组装依赖，用例负责命令流程，领域代码负责服务与端口规则，适配器负责 Linux、文件、N9E、DBA 和 Telegraf 交互。

本次保持现有产品用途、命令名称、配置来源 `/etc/discovery.ini`、N9E/DBA/Telegraf 等外部系统，以及 `spec.md` 已确认的服务与端口兼容行为。Go 最低兼容基线为 1.19；CentOS 6 不支持，目标 Linux 使用 systemd。按用户决定，本次不把 Telegraf 与 N9E agent 的实际版本作为范围或门槛。

以下确认的行为是本计划的实现约束，即使它们与常见 CLI 设计不同：

- `query` 检查 Kafka exporter，但不启动它；未运行时记录错误并发飞书通知，然后继续查询已启用后端。
- 普通 `update` 将新发现的 `PID:::service` 项先写入历史，再运行后端；不清除本次未发现的旧项。
- 普通 `query`、`update`、`delete` 的后端错误记日志、发通知、继续其他后端，`app.Run` 返回 `nil`。
- `update_force` 某后端清理失败时，停止该后端的更新，继续其他后端，汇总清理错误并返回失败。
- `delete` 采用配置指定的 N9E 端口目录和 Telegraf 配置路径，不新增资源清单；这些路径必须专供 Discovery 管理的资源使用。人工维护的 N9E 分支保留。
- DBA 注销请求保持旧实现发送空 `ports` 映射；不改变或推断接口的服务端业务语义。

## 2. 当前包结构与依赖方向

本节描述当前已实现的分层和包职责，作为 SDD 的技术设计说明。用户可观察行为仍以 `spec.md` 为准；未来若代码结构变化，应同步更新本节和架构文档。

```text
cmd/discovery/                 参数入口、配置加载、依赖组装、退出码

internal/app/                  Options 参数解析、Runner 命令编排、日志/通知报告接口
internal/domain/               Service、Snapshot、端口规范化与监控端口选择
internal/discovery/            Discoverer 抽象
internal/discovery/linux/      Linux 服务采集、进程识别、Kafka exporter 检查/启动
internal/backend/              Backend 抽象
internal/backend/n9e/          N9E agent 状态、inner 租户、端口文件、分支挂载
internal/backend/telegraf/     DBA API、服务探测、Telegraf 配置生成和服务重启
internal/history/              历史存储接口
internal/history/jsonstore/    JSON 历史读写和原子替换
internal/config/               INI 配置结构、加载和验证
internal/platform/httpclient/  HTTP 请求、超时、可重试请求封装
internal/platform/linux/       systemd 服务管理和命令执行器
internal/logging/              日志实现
internal/notify/               飞书通知实现
```

依赖与组装关系：

```text
cmd/discovery
  ├── 组装 internal/app.Runner
  ├── 注入 internal/discovery/linux.Collector 与 KafkaExporter
  ├── 注入 internal/history/jsonstore.Store
  └── 按 SwitchOn 注入 N9E、Telegraf 后端

internal/app
  ├── 依赖 domain、discovery.Discoverer、history.Store、backend.Backend
  └── 通过 Reporter / ExporterManager 抽象记录结果和协调 exporter

backend、discovery、history 的具体实现
  └── 在内部使用 config、platform/httpclient、platform/linux 和操作系统能力
```

这是以包边界隔离外部依赖的单进程程序，不是完整的 Clean Architecture 实现：Go 接口由使用方附近定义，入口负责手动依赖组装；目前部分 adapter 仍直接使用文件系统、网络库或 `os/exec`。`domain` 不导入这些外部系统实现。

## 3. 当前分层与各层职责

### 3.1 进程入口：`cmd/discovery`

`main.go` 是 composition root。`run` 先解析命令，再加载和校验 `/etc/discovery.ini`，之后创建 logger、notifier、HTTP client、systemd manager、Runner 和启用的后端，最后把 Runner 返回值映射为进程退出码。`buildBackends` 按 `SwitchOn` 构造后端；`both` 固定为 N9E 在前、Telegraf 在后。

### 3.2 应用层：`internal/app`

`command.go` 解析命令和 `--debug`。`runner.go` 中的 `Runner` 统一编排 `query`、`update`、`update_force` 与 `delete`：控制发现和历史读写时机、调用 exporter 能力、按顺序执行后端，并执行已确认的错误/通知策略。`Reporter` 把日志和通知抽象给 Runner 使用。

后端边界当前定义为 `backend.Backend`，包含 `Query`、`Update`、`Clean`、`Apply`、`Delete`；普通更新传递 `domain.Snapshot` 与 `map[string]int` 增量，强制更新通过 `Clean` 后调用 `Apply`。这些接口当前没有把 `context.Context` 作为方法参数，adapter 内部在需要时创建 context。

### 3.3 领域层：`internal/domain`

当前领域模型包含 `Service` 和 `Snapshot`。`NormalizePorts` 去重并排序端口，`SelectMonitorPort` 按已确认的服务规则选择监控端口，`NewService` 组合并验证服务记录。历史键继续使用 `PID:::service`。

目前没有 `ChangeSet`、独立的 `HistoryDelta` 或通用 reconcile 模型；历史差异由 Runner 基于 `map[string]int` 计算。若未来引入更强的期望状态或新增/变更/删除集合，应先在规格确认行为，再扩充领域模型，不能把设计草图当成现有能力。

### 3.4 本机发现层：`internal/discovery`

`discovery.Discoverer` 定义一次服务发现并返回 `domain.Snapshot`。Linux 实现在 `discovery/linux/collector.go`：调用配置中的扫描命令，解析端口输出，结合 `/proc/<pid>/comm`、进程命令行和 `JAVAFeature` 识别服务，最后选择监控端口。

Kafka exporter 实现在同目录的 `exporter.go`，由应用层单独调用：`query` 只检查；`update` 和 `update_force` 可启动缺失 exporter，并将其加入本次快照。`internal/discovery/discovery.go` 还保留一个当前未被 Runner 使用的 `ExporterChecker` 接口；实际检查与修复由 `internal/app.ExporterManager` 承担，后续可考虑合并重复抽象。当前采集器中的 `ShellRunner` 直接封装 `/bin/sh -c`；systemd 使用的 `ExecExecutor` 属于 `platform/linux`，二者边界应在后续改动中保持清楚。

### 3.5 后端层：`internal/backend`

`backend.Backend` 是 Runner 使用的后端接口。N9E 实现在 `backend/n9e`：检查 agent、更新时确保租户为 `inner`、写端口监控文件并绑定自动服务分支；清理时保留配置列出的人工分支。Prometheus/Telegraf 实现在 `backend/telegraf`：将增量端口登记到 DBA、解析标签、探测对应服务、生成并写入 Telegraf 配置、重启并检查 Telegraf；清理时移除专用配置路径并按旧实现发送空 `ports` 注销请求。

两个 adapter 共享发现快照，但内部动作和外部协议各自实现。清理路径专用是 AC-8 的必要前提，具体边界以 `spec.md` 已确认的决策为准。

### 3.6 历史、配置和平台支撑

- `internal/history.Store` 抽象历史读写；`history/jsonstore.Store` 读取旧 JSON 格式，并通过临时文件和原子替换保存。何时加载、追加、重建或清空由 Runner 决定。
- `internal/config` 把 INI 映射为配置结构并校验后端开关、必填项、URL、路径及 Java 特征格式。配置由入口加载后传入用例和 adapter。
- `internal/platform/httpclient` 封装 HTTP 超时和显式允许重试的请求；`internal/platform/linux` 封装 systemd `is-active`、`restart` 与命令执行。
- `internal/logging` 与 `internal/notify` 分别实现日志和飞书通知；应用层通过 Reporter 组合使用。

### 3.7 当前架构与最佳实践参考的差异

分层目标保持“入口组装、应用编排、领域规则、adapter 承担副作用”，但当前实现以小型单体程序为尺度，并未逐项拆出最佳实践参考中的文件或接口。比如四个命令仍由一个 `Runner` 实现，后端用 `map[string]int` 传递变化，没有 context-aware 的统一接口，也没有统一封装所有文件/命令 I/O。以上是当前实现事实；是否进一步拆分应根据实际复杂度和新的需求决定，不作为本次已完成能力描述。

## 4. 命令执行流程

### `query`

1. 加载和校验配置，组装启用后端。
2. 发现本机服务，读取并打印历史差异。
3. 检查 Kafka exporter；未运行时记日志、发飞书，不启动且不阻断后续查询。
4. 按顺序查询 N9E agent、Telegraf 状态；不修改租户或受管理资源。
5. 后端错误记日志并通知；继续其他后端；`app.Run` 返回 `nil`。

### `update`

1. 加载、校验配置并发现一次服务快照。
2. 检查并按规则修复 Kafka exporter。
3. 按当前追加式策略更新 JSON 历史，先于后端操作写入。
4. 按 N9E、Telegraf 的顺序执行各自更新。
5. 单后端失败时记日志、通知并继续下一个；最终 `app.Run` 返回 `nil`。

### `update_force`

1. 加载、校验配置并发现一次服务快照；按更新命令规则处理 Kafka exporter。
2. 清空并重建服务历史。
3. 对每个后端先清理该后端受管理资源，再应用完整快照。
4. 某后端清理失败时停止该后端剩余步骤，继续其他后端；汇总清理失败并返回错误。
5. 后端清理成功、但完整应用失败时，记录日志和通知，继续其他后端，`app.Run` 返回 `nil`；只有清理失败汇总并使命令失败。

### `delete`

1. 加载并校验删除所需配置；不启动 exporter，不执行租户注册或变更。
2. 清理 N9E 专用端口目录中的监控文件，并清理非人工维护的 N9E 服务分支。
3. 删除专用 Telegraf 配置路径、检查/重启 Telegraf，并调用 DBA 注销接口。
4. 清理服务历史。
5. 多后端错误记日志、通知并继续；`app.Run` 返回 `nil`。

调用 DBA 注销时保持旧实现的空 `ports` 请求；隔离测试只检查请求结构和 HTTP/响应错误，不推断 DBA 服务端对空映射的解释。

## 5. 错误、重试和日志策略

- 所有 N9E/DBA 网络调用设置有限超时。
- 可重试远程调用首次失败后等待 3 秒重试一次；仍失败则返回错误。非幂等请求先确认是否可安全重放；不安全时必须把重试策略作为规格偏差提交评审。
- 日志和飞书通知不得输出 token、密码或完整认证连接串。
- 按 FR-5/FR-9 实现普通命令的“日志+通知、继续后端、`app.Run` 返回 nil”行为；按 AC-7/AC-9 实现 `update_force` 清理错误聚合例外。
- 本计划依照已确认的 `constitution.md` 第 4 条和 `spec.md` Q4 执行：命令规格明确各类失败的返回、通知和继续策略，满足失败对运维人员可见的原则。该行为属于原则允许的具体化，不构成未批准的例外。

## 6. 数据与兼容策略

- 保持现有 JSON 历史路径与序列化结构；不要求用户手动迁移已有历史文件。
- 保持 `/etc/discovery.ini` 的主要配置键和命令行形式；若配置结构需要新增字段，提供占位示例并说明默认值。
- 保持当前服务识别、Java 特征、监控端口范围、手动分支保护和后端 API 语义。
- 不把当前工作站的开发工具配置、IDE 文件或日志作为运行时输入。
- 本次验证 Go 1.19 兼容构建；用户决定不将部署中的 Telegraf 与 N9E agent 版本纳入实施门槛。

## 7. 验证策略与验收映射

验证分层进行，任何单元测试不得访问生产 API、真实数据库或重启系统服务。

| 覆盖范围 | 验证方法 | 对应规格 |
| --- | --- | --- |
| 参数和配置 | 表驱动校验命令默认值、非法命令、`SwitchOn`、缺项和路径；配置错误发生在副作用前 | FR-1、FR-2；AC-1、AC-2 |
| Linux 服务发现 | 固定的 netstat、`/proc`、ps 样本验证 Java/非 Java 识别、去重和端口映射 | FR-3；AC-10、AC-12 |
| 领域与历史 | 表驱动验证 `PID:::service` 追加、不删除旧项、query 不写、force 重建、JSON 兼容和原子写入失败 | FR-4；AC-6、AC-7、AC-10 |
| query | exporter 存活/缺失；缺失时不启动、发通知并继续 N9E/Telegraf；query 不修改历史或配置 | FR-8；AC-5 |
| `both` 用例编排 | fake 后端验证 N9E 先于 Telegraf；第一个失败仍调用第二个；普通命令记录通知且 `Run` 返回 nil | FR-5、FR-9；AC-4、AC-9 |
| `update_force` | mock 后端分别注入清理成功/失败；失败后该后端不更新、其他后端继续、错误被汇总返回 | FR-9；AC-7、AC-9 |
| N9E 适配器 | 内存 `RoundTripper` 验证目标租户 `inner`；临时目录验证端口文件；fixture 验证人工分支不删除 | FR-6；AC-8、AC-11 |
| DBA/Telegraf 适配器 | 内存 `RoundTripper` 验证请求、标签和注销；临时目录验证配置生成/删除；fake 服务管理器验证重启分支 | FR-7；AC-8 |
| 安全与平台 | 静态样例验证日志脱敏；在支持的 systemd Linux 环境做隔离集成验证 | FR-2、FR-10；AC-2、AC-13 |

合并前验收以所有 AC 有对应验证记录为准。验证结果记录通过/失败、环境和偏差；偏差需回写规格或计划。

## 8. 风险、前置条件与回退

| 风险 / 前置条件 | 处置 |
| --- | --- |
| 命令级错误策略若未完整记录，可能导致原则与实现不一致 | `spec.md` 明确返回、通知及继续策略；实现和验收覆盖各类失败路径，行为变化时同步评审更新规格与计划 |
| 删除整个配置路径可能删除非 Discovery 文件 | 用户已确认 N9E 目录与 Telegraf 路径专用；实现仍需用隔离目录验证实际清理边界 |
| DBA 空端口注销语义未知 | 按用户决定保持旧实现发送空映射；只用 mock 验证请求结构，不推断或改变服务端语义 |
| 普通 update 先写历史，后端失败会漏掉重试增量 | 保持已批准行为并写入运维说明；若用户不接受此风险，重新打开 Q3 |
| 旧系统版本和服务管理命令差异 | 不支持 CentOS 6；运行目标为 systemd Linux。本次不核实 Telegraf/N9E agent 版本 |

实现采用独立分支和小提交；每个阶段失败时回到最近一个可构建、可验证的提交。配置和历史文件格式保持兼容，后端资源操作支持重复执行。上线先在隔离机器验证，再小范围部署；回退使用上一版可执行文件和部署前备份的配置/历史文件。生产 N9E/DBA 变更的回退按各后端 API 能力单独制定。

## 9. 计划完成条件

- `constitution.md` 与本规格的失败语义一致，并已获确认。
- 专用清理路径和 DBA 旧请求格式已确认；目标运行平台为 systemd Linux，组件版本按用户决定不作为本次门槛。
- 每个 FR/AC 对应至少一个实现任务和验证任务。
- `tasks.md` 的每项任务有依赖、产出和完成判据。
- 用户评审通过 `plan.md` 与 `tasks.md` 后，才开始实现。

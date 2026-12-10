# 技术设计

## 组件与运行时组装

CLI 位于 `cmd/discovery`。它建立响应 SIGINT/SIGTERM 的进程 context，解析命令、加载并验证配置，创建日志和通知器、HTTP 客户端、systemd 管理器、Linux 发现器和 JSON 历史存储，再将依赖注入 `internal/app.Runner`。`SwitchOn` 决定后端集合；`both` 按 N9E、Prometheus/Telegraf 的顺序组装。context 沿 ports 传到外部 I/O；取消后不再执行后续阶段。

`Runner` 执行 `query`、`update`、`update_force`、`delete`。它通过窄接口调用发现器、历史存储、exporter 管理器、监控后端和报告器。命令的完整顺序、错误策略和副作用以[系统基线](specs/system-baseline.md)为准。

从整体职责看，Discovery 在 Linux 本机采集并识别服务，由应用层编排历史和命令流程，再把同一发现快照交给已启用的监控后端。N9E 后端维护主机监控资源；Prometheus/Telegraf 后端通过 DBA 登记端口和标签，并生成 Telegraf 采集配置。

## 命令行示例

默认读取 `/etc/discovery.ini`；当前 CLI 不提供配置文件路径参数。以下命令需在已部署 Discovery 的 Linux 主机上执行，二进制路径使用占位符：

```sh
./<discovery-binary> query
./<discovery-binary> update
./<discovery-binary> update_force
./<discovery-binary> delete
./<discovery-binary> --debug query
./<discovery-binary> --debug update
```

未指定命令时等同于 `query`。`--debug` 可与上述任一命令一起使用。配置文件由部署环境提供，文档不包含账号或令牌值。

## 数据流

```mermaid
flowchart LR
    CLI[cmd/discovery<br/>命令行入口] --> CONFIG[internal/config<br/>加载与校验]
    CLI --> RUNNER[internal/app.Runner<br/>命令流程编排]
    RUNNER --> PORTS[internal/app/ports<br/>应用依赖契约]
    CLI -.组装.-> DISC
    CLI -.组装.-> HIST
    CLI -.组装.-> N9E
    CLI -.组装.-> TGF
    CLI -.组装.-> REPORT
    DISC[internal/adapters/discovery/linux<br/>本机服务发现] -.实现.-> PORTS
    DISC --> DOMAIN[internal/domain<br/>服务与端口规则]
    HIST[internal/adapters/history/jsonstore<br/>服务历史] -.实现.-> PORTS
    N9E[internal/adapters/backend/n9e<br/>N9E 主机监控] -.实现.-> PORTS
    TGF[internal/adapters/backend/telegraf<br/>DBA 与 Telegraf] -.实现.-> PORTS
    N9E --> PLATFORM[internal/platform<br/>HTTP、日志与 systemd]
    TGF --> PLATFORM
    TGF --> DBA[DBA 平台]
    RUNNER --> REPORT[internal/adapters/reporter<br/>日志与通知组合]
    REPORT --> LOG[internal/platform/logger<br/>运行日志]
    REPORT --> NOTIFY[internal/adapters/notify<br/>飞书通知]
```

Linux 采集器通过配置的命令和 `/proc` 识别 Java、非 Java 服务；`domain.Snapshot` 保存规范化服务记录及监控端口。应用层以 `PID:::service` 标识对照 JSON 历史并生成增量，再把同一快照传给启用的后端。普通更新的新增历史只在全部后端成功后提交；后端失败时保留历史以便下次重试。N9E 后端维护 agent 状态、专用端口文件和服务分支；Telegraf 后端在 DBA 登记前预检新增服务，并从完整快照生成配置。

## 外部交互与失败边界

- N9E 后端通过 HTTP API、systemd 状态和专用端口文件维护 Discovery 管理的资源。
- Telegraf 后端先预检凭据、服务和文件路径，再通过 DBA HTTP API 登记增量端口；配置文件由完整快照生成，空增量不触发重写，强制应用空快照会清空 Discovery 专用配置。指标输出由主机现有的 Telegraf 主配置决定。
- HTTP 客户端提供请求超时及可显式启用的安全重试；具备重放安全性的请求首次失败后等待 3 秒重试一次。
- JSON 历史存储负责本地历史读写；应用用例决定何时保存或清空。
- 日志与通知负责向运维人员报告；通知失败不得替代原始操作错误。

## 当前架构注意事项

`internal/app/ports` 定义用例使用的发现、历史、后端、exporter 和报告契约；实现位于 `internal/adapters`。`internal/platform` 只提供 HTTP 与 Linux/systemd 等通用技术能力。`cmd/discovery` 负责实例化这些实现并组装依赖，应用层不构造具体外部客户端。

## 验证范围

验证命令和构建目标见[构建说明](../build.md)。单元测试覆盖不依赖生产环境的规则及用例；Linux/systemd、N9E、DBA 和 Telegraf 集成验收需单独记录实际环境和结果。未执行的检查不得标记为通过。

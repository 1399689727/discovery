# 技术设计

## 组件与运行时组装

CLI 位于 `cmd/discovery`。它解析命令、加载并验证配置，创建日志和通知器、HTTP 客户端、systemd 管理器、Linux 发现器和 JSON 历史存储，再将依赖注入 `internal/app.Runner`。`SwitchOn` 决定后端集合；`both` 按 N9E、Prometheus/Telegraf 的顺序组装。

`Runner` 执行 `query`、`update`、`update_force`、`delete`。它通过窄接口调用发现器、历史存储、exporter 管理器、监控后端和报告器。命令的完整顺序、错误策略和副作用以[系统行为规格](specs/discovery-operations/spec.md)为准。

从整体职责看，Discovery 在 Linux 本机采集并识别服务，由应用层编排历史和命令流程，再把同一发现快照交给已启用的监控后端。N9E 后端维护主机监控资源；Prometheus/Telegraf 后端通过 DBA 登记端口和标签，并生成 Telegraf 采集配置。

## 数据流

```mermaid
flowchart LR
    CLI[cmd/discovery<br/>命令行入口] --> CONFIG[internal/config<br/>加载与校验]
    CLI --> RUNNER[internal/app.Runner<br/>命令流程编排]
    RUNNER --> DISC[internal/discovery/linux<br/>本机服务发现]
    DISC --> DOMAIN[internal/domain<br/>服务与端口规则]
    RUNNER --> HISTORY[internal/history/jsonstore<br/>服务历史]
    RUNNER --> N9E[internal/backend/n9e<br/>N9E 主机监控]
    RUNNER --> TGF[internal/backend/telegraf<br/>DBA 与 Telegraf]
    N9E --> PLATFORM[internal/platform<br/>HTTP、文件与 systemd]
    TGF --> PLATFORM
    TGF --> DBA[DBA 平台]
    RUNNER --> REPORT[internal/logging + internal/notify<br/>日志与通知]
```

Linux 采集器通过配置的命令和 `/proc` 识别 Java、非 Java 服务；`domain.Snapshot` 保存规范化服务记录及监控端口。应用层以 `PID:::service` 标识对照 JSON 历史并生成增量，再把同一快照传给启用的后端。N9E 后端维护 agent 状态、专用端口文件和服务分支；Telegraf 后端负责 DBA 登记、服务探测、配置生成及 systemd 服务操作。

## 外部交互与失败边界

- N9E 后端通过 HTTP API、systemd 状态和专用端口文件维护 Discovery 管理的资源。
- Telegraf 后端通过 DBA HTTP API、服务探测、配置文件和 systemd 操作完成登记、写配置与重启；指标输出由主机现有的 Telegraf 主配置决定。
- HTTP 客户端提供请求超时及可显式启用的安全重试；具备重放安全性的请求首次失败后等待 3 秒重试一次。
- JSON 历史存储负责本地历史读写；应用用例决定何时保存或清空。
- 日志与通知负责向运维人员报告；通知失败不得替代原始操作错误。

## 当前架构注意事项

`internal/backend` 仅定义后端接口，具体 N9E 和 Telegraf 实现各自持有配置并直接调用平台 HTTP、Linux 服务能力。后续边界变化应以实际需要为依据，先更新相关规格与设计，再实施并验证，不预设需要迁移目录或引入额外抽象。

## 验证范围

验证命令和构建目标见[构建说明](../build.md)。单元测试覆盖不依赖生产环境的规则及用例；Linux/systemd、N9E、DBA 和 Telegraf 集成验收需单独记录实际环境和结果。未执行的检查不得标记为通过。

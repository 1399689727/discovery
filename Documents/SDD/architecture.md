# 项目架构约定

## 目标

本文件定义 Discovery 的包职责、依赖方向和架构评审要求。Go 通用工程实践遵循[Go 项目通用开发规范](/Users/wecash/.codex/standards/Go%20project%20standard.md)；项目当前组件组装与数据流见[技术设计](design.md)，用户可观察行为见[系统基线](specs/system-baseline.md)。

## 当前包职责

```text
cmd/discovery/                 CLI 参数、配置加载与依赖组装
internal/app/                  命令用例编排、历史差异与报告流程
internal/app/ports/            应用用例消费的外部依赖接口
internal/domain/               服务模型、端口规范化和监控端口规则
internal/adapters/discovery/linux/ Linux 服务发现与 Kafka exporter 管理
internal/adapters/backend/n9e/     N9E v3 后端
internal/adapters/backend/telegraf/ DBA 与 Prometheus/Telegraf 后端
internal/adapters/history/jsonstore/ JSON 服务历史文件存储
internal/adapters/notify/      飞书通知实现
internal/adapters/reporter/   组合日志和通知，实现应用报告接口
internal/config/               INI 配置加载与验证
internal/platform/httpclient/  HTTP 超时、响应处理和受控重试
internal/platform/linux/       systemd 与命令执行能力
internal/platform/logger/      通用运行日志能力
```

## 依赖方向

1. `cmd/discovery` 是组合根：创建配置、平台日志、通知、发现器、历史存储和监控后端，再注入 `app.Runner`。
2. `internal/app` 只依赖 `internal/app/ports` 与 `internal/domain`；ports 由应用用例定义，描述用例需要的最小能力。
3. `internal/adapters` 放置 ports 的具体实现及其组合。适配器可依赖领域模型与通用 platform 能力，不反向依赖 `cmd`。
4. `internal/platform` 提供可复用的底层技术能力，例如日志、HTTP 请求策略和 Linux/systemd 命令执行，不承载 N9E、飞书等产品语义。
5. `internal/domain` 只承载服务规则和数据，不依赖操作系统、网络、文件或后端 SDK。
6. 依赖流向为 `cmd → app → ports/domain`；`cmd` 另行组装 `adapters`，适配器实现 ports 并调用 `platform`。

## 分层评审要求

- 包名和目录表达稳定职责；不为抽象而增加空壳层或过度拆分小包。
- 应用用例所需的外部依赖契约集中定义在 `internal/app/ports`；具体实现按外部系统或技术边界归入 `internal/adapters`。
- `internal/platform` 保留通用技术能力，包括日志、HTTP 和 Linux/systemd；N9E、飞书等具体外部服务集成放入 `internal/adapters`。
- 用例流程与外部 I/O 可分别验证；单元测试不要求连接生产 API、修改系统配置或重启服务。
- 配置、文件、HTTP、shell 和 systemd 等边界的错误、超时、重试及资源清理行为清楚。
- 新增外部副作用时同步更新系统基线和技术设计；资源清理范围必须可识别为 Discovery 所有。
- 设计评审应记录兼容影响、失败路径、测试策略；不得把尚未实现的目标结构描述为现状。

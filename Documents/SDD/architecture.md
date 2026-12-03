# 项目架构约定

## 目标

本文件定义 Discovery 的包职责、依赖方向和架构评审要求。Go 通用工程实践遵循[Go 项目通用开发规范](../go/go-project-standard.md)；项目当前组件组装与数据流见[技术设计](design.md)，用户可观察行为见[系统行为规格](specs/discovery-operations/spec.md)。

## 当前包职责

```text
cmd/discovery/                 CLI 参数、配置加载与依赖组装
internal/app/                  命令用例编排、历史差异与报告
internal/domain/               服务模型、端口规范化和监控端口规则
internal/discovery/            发现器及 exporter 能力的应用边界
internal/discovery/linux/      Linux 进程、端口和 exporter 采集
internal/backend/              后端契约
internal/backend/n9e/          N9E v3 后端
internal/backend/telegraf/     DBA 与 Prometheus/Telegraf 后端
internal/config/               INI 配置加载与验证
internal/history/              历史存储契约
internal/history/jsonstore/    JSON 历史文件存储
internal/platform/httpclient/  HTTP 超时、响应处理和受控重试
internal/platform/linux/       systemd 与命令执行能力
internal/logging/              运行日志
internal/notify/               飞书通知
```

## 依赖方向

1. `cmd/discovery` 负责创建具体实现并组装 `app.Runner`；应用流程不负责构造具体后端客户端或存储。
2. `internal/app` 通过发现、历史、后端、报告等窄接口编排用例，不应依赖 N9E、Telegraf 的具体实现细节。
3. `internal/domain` 只承载服务规则和数据，不依赖操作系统、网络、文件或后端 SDK。
4. `internal/discovery/linux`、`internal/history/jsonstore`、`internal/backend/*` 和 `internal/platform/*` 承担外部交互；接口应放在使用它的边界附近，并保持足够窄。
5. 跨包增加依赖前，说明该依赖属于业务规则、用例编排还是外部适配；避免形成循环依赖或让领域规则访问 I/O。

## 分层评审要求

- 包名和目录表达稳定职责；不为抽象而增加空壳层或过度拆分小包。
- 用例流程与外部 I/O 可分别验证；单元测试不要求连接生产 API、修改系统配置或重启服务。
- 配置、文件、HTTP、shell 和 systemd 等边界的错误、超时、重试及资源清理行为清楚。
- 新增外部副作用时同步更新系统行为规格和技术设计；资源清理范围必须可识别为 Discovery 所有。
- 设计评审应记录兼容影响、失败路径、测试策略；不得把尚未实现的目标结构描述为现状。

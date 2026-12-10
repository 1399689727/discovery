# Discovery Go 代码结构与类型说明

本文依据当前代码说明主要类型、接口边界及程序组装方式。源码路径均相对于仓库根目录。

## 从命令入口开始

[cmd/discovery/main.go](../../cmd/discovery/main.go) 是组合根。`main` 创建响应 SIGINT/SIGTERM 的进程 context 并调用 `run`；`run` 解析命令、加载配置、创建 logger、HTTP 客户端、systemd 管理器及各 adapter，再将它们放入 `app.Runner`。`buildBackends` 按配置的 `SwitchOn` 创建 N9E 和 Telegraf 后端；启用 `both` 时，顺序为 N9E、Telegraf。

[internal/app/command.go](../../internal/app/command.go) 中的 `Command` 和 `Options` 表示 CLI 命令及调试选项。`ParseArgs` 只解析参数，不执行发现或系统修改。

## 应用层类型与接口

[internal/app/runner.go](../../internal/app/runner.go) 中的 `Runner` 持有用例执行所需依赖，并根据 `Command` 分派 `query`、`update`、`update_force` 和 `delete`。普通更新与强制更新使用独立流程，清理、历史保存、后端调用和错误处理的顺序由 Runner 决定。

接口由消费它们的应用边界定义在 [internal/app/ports/ports.go](../../internal/app/ports/ports.go)：

| 接口 | 应用用途 | 当前实现 |
| --- | --- | --- |
| `Discoverer` | 取得本次服务快照 | `adapters/discovery/linux.Collector` |
| `History` | 读取、保存和清空服务历史 | `adapters/history/jsonstore.Store` |
| `Backend` | 查询、增量更新、完整应用和清理监控资源 | `adapters/backend/n9e.Backend`、`adapters/backend/telegraf.Backend` |
| `ExporterManager` | 检查并按更新流程修复 exporter | `adapters/discovery/linux.KafkaExporter` |
| `Reporter` | 记录运行信息并发送通知 | `adapters/reporter.CombinedReporter` |

这些接口让 Runner 依赖操作能力，不依赖文件格式、HTTP SDK 或 systemd 实现。测试可用同 package fake 替代外部资源。

## 领域与适配器

[internal/domain/service.go](../../internal/domain/service.go) 定义服务记录和 `Snapshot`，用来在一次运行中共享发现结果。Linux 发现适配器 [internal/adapters/discovery/linux/collector.go](../../internal/adapters/discovery/linux/collector.go) 将本机进程、端口和配置转换为领域数据；`exporter.go` 管理 Kafka exporter。

N9E 适配器 [internal/adapters/backend/n9e/backend.go](../../internal/adapters/backend/n9e/backend.go) 实现主机监控资源的查询、更新和清理。Telegraf 适配器 [internal/adapters/backend/telegraf/backend.go](../../internal/adapters/backend/telegraf/backend.go) 实现 `ports.Backend`。其职责按文件分开：`dba.go` 负责 DBA 登记/注销 API，`service_probe.go` 负责凭据解析及服务探测，`config.go` 负责 TOML 渲染和原子写入。

[internal/adapters/history/jsonstore/store.go](../../internal/adapters/history/jsonstore/store.go) 的 `Store` 将领域快照历史保存为 JSON。通知和报告分为 [internal/adapters/notify/feishu.go](../../internal/adapters/notify/feishu.go) 的 `FeishuNotifier` 与 [internal/adapters/reporter/reporter.go](../../internal/adapters/reporter/reporter.go) 的 `CombinedReporter`。通用 HTTP、日志和 Linux/systemd 能力位于 `internal/platform`，产品接口协议则留在对应 adapter。

## 依赖组装路径

```text
main
└── run
    ├── ParseArgs + config.Load
    ├── 创建 logger、HTTP client、systemd manager
    ├── 创建 Collector、Store、KafkaExporter、Reporter、Backend 列表
    └── Runner.Run(ctx, command)
        ├── 通过 ports 调用用例所需能力
        └── adapters 调用本机文件、外部 HTTP 服务或 systemd
```

`context.Context` 从进程入口传入 Runner，并继续传到发现、历史、后端和平台 I/O。这样收到终止信号时，正在等待的操作可取消，Runner 也能停止后续步骤。

## 版本说明

本文只描述当前代码结构，没有在本仓库中对照旧版实现，因此不推断新旧字段或接口变化。示例和引用不包含运行环境凭据。

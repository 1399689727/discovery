# Discovery

Discovery 是运行在 Linux 数据库服务器上的 Go 命令行工具。它扫描本机进程和监听端口，识别数据库及相关服务，并按配置维护监控资源。

Discovery 支持两条监控链路：N9E v3 通过 agent 端口监控文件和服务分支管理主机监控；Prometheus/Telegraf 链路会向 DBA 平台登记端口、获取标签、验证服务并生成 Telegraf 配置。Telegraf 的指标输出由主机已有的主配置决定。

## 运行要求

- Linux 数据库服务器；服务状态检查和重启依赖 systemd。
- Go 1.19 兼容基线。
- 运行配置文件：`/etc/discovery.ini`。仅为启用的监控链路配置所需凭据，并限制配置文件的访问权限；不要将真实凭据提交到仓库、命令行或日志。
- Prometheus/Telegraf 链路所需的中间件账号和权限准备见[构建与运行准备](Documents/build.md#中间件账号准备)。

## 构建与运行

在仓库根目录构建：

```sh
go build -o discovery ./cmd/discovery
```

命令形式如下；未指定命令时默认执行 `query`：

```text
./discovery [--debug] [query|update|update_force|delete]
```

例如：

```sh
./discovery query
./discovery --debug update
./discovery update_force
./discovery delete
```

本地检查、Linux amd64 交叉构建及完整账号准备步骤见[构建说明](Documents/build.md)。

## 文档导航

- [系统行为规格](Documents/SDD/specs/discovery-operations/spec.md)：命令行为、外部副作用和验收标准。
- [技术设计](Documents/SDD/design.md)：运行时组装、数据流和外部交互。
- [项目架构约定](Documents/SDD/architecture.md)：包职责、依赖方向和架构评审要求。
- [SDD 流程说明](Documents/SDD/README.md)：规格、计划、任务和验证文档的使用方式。
- [Go 项目通用开发规范](/Users/wecash/.codex/standards/Go%20project%20standard.md)：Go 包、接口、错误处理、测试和工程实践。

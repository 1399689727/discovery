# Linux 隔离演练步骤

本文用于完成 `tasks.md` 中的 T-062。演练只能连接隔离的 N9E/DBA 测试端点，并使用一次性 Telegraf 服务和专用临时路径；不得复用生产 API、生产凭据或生产清理目录。

## 前置条件

- 一台可丢弃或可快照回滚的 Linux 主机，使用 systemd；确认 `systemctl` 可用。
- Discovery 二进制由 Go 1.19 构建；部署到主机后使用 `discovery query` 验证命令入口。
- 隔离 N9E 测试实例及隔离 DBA API；所有路由、DNS 和代理均不得指向生产环境。
- 若需覆盖 Kafka 流程，准备隔离 Kafka 服务与对应 exporter；更新命令发现 exporter 不在监听时会尝试启动 `/data0/scripts/install/kafka_exporter`。
- `N9eAGENT`、`PromeTelegrafConf`、历史文件与 tag 文件都使用单独的临时目录/文件；核对路径不是 `/`、不是生产路径，且仅该测试实例管理。
- Telegraf 使用可回滚的测试 systemd unit。保留单独的基线配置和快照，以便每步后检查与还原。
- 创建仅用于本轮的 `/etc/discovery.ini`，`SwitchOn=both`；令牌及服务凭据只写入权限为 `0600` 的配置文件，不写入终端记录。将 `Feishu` 留空，避免通知发往真实机器人；需要验证通知成功路径时，使用单元测试中的内存 HTTP transport。

## 演练步骤

在隔离主机上以 Discovery 的实际运行用户逐项执行，每条命令保存退出码、日志和测试端状态：

1. **配置门槛**：备份现有 `/etc/discovery.ini`（如有），放入本次临时配置；先用一份缺少必填键的配置执行命令，确认返回配置错误且没有调用 N9E/DBA、扫描服务或改动文件。恢复有效隔离配置。
2. **只读查询**：执行 `discovery query`。确认只读取历史、检查 exporter/agent/Telegraf 状态；历史 JSON、N9E 端口目录、Telegraf 配置及 Telegraf 服务状态均未被 Discovery 改写或重启。后端失败应记录通知并继续执行另一个后端。
3. **增量更新**：执行 `discovery update`。确认本机只扫描一次；历史在后端前追加；N9E 租户设为 `inner` 并更新专用端口文件/自动分支；DBA 收到本次增量端口；生成的 Telegraf 文件内容有效且仅包含新增服务，服务重启后状态正常。
4. **重复更新**：再次执行 `discovery update`。确认历史不重复追加同一服务，DBA 收到的增量符合旧行为，其他端点状态保持健康。
5. **强制重建**：执行 `discovery update_force`。确认历史重建；各后端先清理再完整应用；N9E 人工分支仍存在。若某一后端清理失败，确认该后端没有继续更新、另一个后端仍运行，命令返回非零。
6. **删除清理**：执行 `discovery delete`。确认仅清理临时 N9E 端口目录和临时 Telegraf 配置、重启测试 Telegraf、向 DBA 发出与旧实现一致的空 `ports` 映射注销请求；人工分支仍存在，历史按规格清空。
7. **回滚**：记录测试结果后销毁测试凭据与临时数据，恢复快照/测试 unit；确认生产端无请求，隔离主机回到基线。

## 结果记录

在 `tasks.md` 的 T-062 下记录演练日期、Linux 发行版/架构、Go 版本、测试实例标识（不含令牌）、每步退出码、关键断言及失败项。不要把令牌、服务密码、完整带凭据的配置或生产地址写入记录。只有所有步骤通过且 AC-1–AC-13 的证据完整后，才勾选 T-062。

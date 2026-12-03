# Discovery 重构设计

> 本文记录整体重构后的目标结构和关键设计选择。实现进度与逐项验证以 `Documents/SDD/specs/discovery-refactor/tasks.md` 为准；命令流程图和模块职责见 [架构说明](架构说明.md)。

## 1. 设计目标

Discovery 运行在 Linux 数据库服务器上，负责发现本机数据库相关服务，并协调 N9E v3 或 DBA/Telegraf 监控配置。重构需要让命令流程清楚、同一运行只扫描一次、关键规则能隔离验证，并把生产副作用限制在 Discovery 自己管理的资源上。

依赖关系按以下方向组织：

```text
cmd/discovery → internal/app → domain 与使用方接口
                          ↑
             Linux、文件、N9E、DBA/Telegraf 适配器
```

领域规则不依赖远端 API、文件系统、shell 或 systemd。入口负责创建依赖；应用层负责决定调用顺序、失败后的继续策略和命令退出结果；适配器负责翻译本机和远端 I/O。

## 2. 代码结构

```text
cmd/discovery/                 参数解析、配置加载、依赖组装、退出状态
internal/app/                  query/update/update_force/delete 用例编排
internal/domain/               服务身份、快照、端口归一化与选择规则
internal/discovery/            发现接口
internal/discovery/linux/      Linux 进程/端口采集与 Kafka exporter 管理
internal/backend/              后端接口
internal/backend/n9e/          N9E API、agent 状态、端口文件和分支挂载
internal/backend/telegraf/     DBA API、服务检查、Telegraf TOML 和 systemd
internal/history/              历史接口
internal/history/jsonstore/    兼容原格式的 JSON 历史实现
internal/config/                INI 读取、验证、N9E 分支解析
internal/platform/httpclient/  HTTP 超时与可控重试
internal/platform/linux/       命令执行与 systemd 管理
internal/logging/              日志实现
internal/notify/                飞书通知实现
.legacy/original/               重构前 Go 源码归档
```

包不按类或函数机械拆分。只有当职责或依赖边界确实不同，再将实现拆为独立文件或包。旧实现保存在 `.legacy/original/`，不参与新程序构建；归档时不带入真实配置文件。

## 3. 核心数据与依赖注入

- `domain.Service` 表示服务 PID、名称、全部监听端口和选定的监控端口。
- `domain.Snapshot` 以兼容历史文件的 `PID:::service` 为键，多个后端共享同一快照。
- `history.Store` 读写原有 JSON map；普通更新追加新键，force 重建，query 只读，delete 清空。
- `backend.Backend` 定义后端查询、增量更新、清理、完整应用和删除能力；N9E 与 Telegraf 的差异留在各自适配器中。
- systemd、HTTP transport、命令执行器、通知器和临时文件均可替换或隔离测试。

应用层按接口接收快照与历史差异，避免重复扫描或把 N9E/Telegraf 的 API 类型带入领域层。配置只在 CLI 入口读取并验证后传入后端构造器，不使用包级可变配置。

## 4. 命令流程约束

1. CLI 解析命令并读取 `/etc/discovery.ini`；无效参数和配置在外部副作用前失败。
2. `query` 扫描一次、读取历史、检查 exporter 和启用后端。Exporter 缺失只记录并通知，不启动。
3. `update` 扫描一次，按需启动 Kafka exporter，先保存追加式历史，再依次更新后端。
4. `update_force` 保存当前快照，再对每个后端先清理后完整应用。清理失败只跳过该后端应用，其他后端继续，清理错误汇总为命令失败。
5. `delete` 清理各启用后端管理的资源，然后清空历史，不依赖本机当前服务列表定位删除目标。
6. `SwitchOn=both` 始终按 N9E、Telegraf 的顺序执行。普通后端错误记日志、通知并继续；force 清理错误按上述规则返回。

`query` 的只读边界允许产生诊断日志和通知，但不修改服务历史、受管配置或服务状态。Exporter 修复只由更新命令触发。

## 5. 副作用边界

- **N9E 文件**：`N9eAGENT` 是 Discovery 专用目录；只在其中写入或清理 Discovery 的端口监控文件。
- **Telegraf 配置**：`PromeTelegrafConf` 是 Discovery 专用文件或路径；只清理该路径，不遍历或删除其他 Telegraf 配置。
- **N9E 分支**：按配置识别自动维护分支；人工维护分支保留。租户目标为 `inner`，query/delete 不修改租户。
- **DBA 注销**：严格保持旧实现的空 `ports` 映射请求格式；本次不重新定义 DBA 服务端语义。
- **远程调用**：配置超时；首次失败后等待 3 秒再试一次，之后返回错误。认证信息只通过请求头或受管 Telegraf 配置传递，不进入日志。

N9E 目录与 Telegraf 路径专用性已由用户确认。真实系统操作不在单元测试中执行；部署前仍需在隔离 systemd Linux 环境检查权限、配置内容和回退步骤。

## 6. 验证设计

- 纯规则：用表驱动样例验证服务识别、端口排序、端口选择和历史差异。
- 应用用例：用 fake Discoverer、HistoryStore、Backend、ExporterManager 和 Reporter 检查一次扫描、调用顺序及错误分支。
- HTTP：用内存 transport 验证 N9E/DBA 请求、认证头、重试、错误响应和空 `ports` 请求，不接生产 API。
- 文件：用临时目录验证历史与 N9E/Telegraf 受管文件读写和清理边界。
- 服务管理：fake systemd 管理器验证状态和重启流程，不操作宿主机服务。
- 构建：目标兼容基线为 Go 1.19，目标运行平台为使用 systemd 的 Linux；Telegraf/N9E agent 具体版本按用户决定不作为本次门槛。

验收依据是规格 `AC-1` 至 `AC-13`。验证结果和剩余部署前置条件应记录在 SDD 任务清单中，不用“代码能编译”替代后端行为验收。

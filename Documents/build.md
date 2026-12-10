# 构建与运行准备

Discovery 是运行在 Linux 数据库服务器上的 Go 命令行工具：它发现本机服务，并按配置维护 N9E v3 或 Prometheus/Telegraf 监控链路。系统背景和用户可观察行为见[系统基线](SDD/specs/system-baseline.md)，组件职责与数据流见[技术设计](SDD/design.md)。

## 兼容基线

Go 版本以仓库根目录 `go.mod` 的 `go` 声明为准，目前为 Go 1.19。运行目标为 Linux 数据库服务器；服务管理操作依赖 systemd。

## 运行准备

运行前在 Linux 数据库服务器准备 `/etc/discovery.ini`，并按启用的监控链路准备相应的服务账号。调用形式如下，未指定命令时默认为 `query`：

```text
discovery [--debug] [query|update|update_force|delete]
```

```sh
./discovery query
./discovery --debug update
```

凭据应通过权限受限的 `/etc/discovery.ini` 提供，不要写入版本控制、命令行记录或日志。DBA、N9E 和飞书令牌属于平台接口凭据，应按配置要求设置；下列账号是 Prometheus/Telegraf 更新流程用于服务验证和采集的中间件账号。四项 `user:::password` 配置均可留空以匿名探测；配置非空时用户名必须存在且格式必须正确，否则更新报错。

| 中间件 | Discovery 配置项 | 凭据来源或用途 |
| --- | --- | --- |
| MySQL | `[pro] MyUserPwd=user:::password` | 验证 MySQL 连接并生成 `inputs.mysql`。 |
| MongoDB | `[pro] MgoUserPwd=user:::password` | 验证连接并生成 `inputs.mongodb`。 |
| RabbitMQ | `[pro] RabbitUserPwd=user:::password` | 验证 `/api/overview` 并生成 `inputs.rabbitmq`。 |
| Elasticsearch | `[pro] ESUserPwd=user:::password` | 请求 `/_cat/nodes` 并生成 `inputs.elasticsearch`。 |
| Redis / Codis | 本机 Redis 配置文件 | Discovery 从对应配置文件读取 `requirepass`；没有密码指令时按匿名探测。密码读取或认证失败会记录并通知，但仍登记服务并生成 Telegraf 配置。 |

## 中间件账号准备

仅为实际监控的中间件创建对应账号。以下示例使用占位密码；权限和 API 需结合部署的中间件版本及安全策略确认。

### MySQL

Discovery 使用配置的凭据验证连接并生成 `inputs.mysql` 配置。现有账号示例：

```sql
GRANT SELECT, PROCESS, SHOW DATABASES, SUPER, REPLICATION CLIENT ON *.* TO 'zbxmonitor'@'%' IDENTIFIED BY '<MYSQL_PASSWORD_HASH>';
```

### MongoDB

Discovery 使用配置的凭据验证连接并生成 `inputs.mongodb` 配置。监控角色示例：

```javascript
use admin
db.createUser({
  user: "zbxmonitor",
  pwd: "<MONGO_PASSWORD>",
  roles: [
    { role: "readAnyDatabase", db: "admin" },
    { role: "clusterMonitor", db: "admin" }
  ]
})
```

### RabbitMQ

Discovery 通过 `/api/overview` 验证 HTTP API 并生成 `inputs.rabbitmq` 配置。账号示例：

```sh
./sbin/rabbitmqctl add_user n9e_monitor '<RABBITMQ_PASSWORD>'
./sbin/rabbitmqctl set_user_tags n9e_monitor administrator
```

### Elasticsearch

Discovery 请求 `/_cat/nodes` 验证服务并生成 `inputs.elasticsearch` 配置。创建监控角色和用户的示例：

```sh
curl -u '<ADMIN_USERNAME>:<ADMIN_PASSWORD>' -X POST 'localhost:9200/_security/role/monitoring_role' \
  -H 'Content-Type: application/json' -d '
{
  "cluster": ["monitor"],
  "indices": [{"names": ["*"], "privileges": ["read"]}]
}'

curl -u '<ADMIN_USERNAME>:<ADMIN_PASSWORD>' -X POST 'localhost:9200/_security/user/zbxmonitor' \
  -H 'Content-Type: application/json' -d '
{
  "password": "<ELASTICSEARCH_PASSWORD>",
  "roles": ["monitoring_role"],
  "full_name": "Monitoring User",
  "email": "monitoring_user@example.com"
}'
```

### Redis / Codis

Discovery 从本机配置文件读取 Redis 密码：Redis 使用 `/etc/redis_<port>.conf`；Codis 从 `/data0/codis*` 下匹配的 Redis 配置文件读取。此处没有单独的账号创建命令。

表中的账号权限是现有配置记录，不代表所有权限都是连接探测本身的最低权限。部署时应按中间件版本和组织的权限策略核定。

## 本地检查与构建

从仓库根目录执行：

```sh
gofmt -w $(find ./cmd ./internal -type f -name '*.go')
go vet ./...
go test -count=1 ./...
go build -o discovery ./cmd/discovery
```

## Linux amd64 构建

```sh
GOOS=linux GOARCH=amd64 go build -o discovery ./cmd/discovery
```

构建产物写入当前工作目录。部署位置、主机地址和传输方式由环境发布流程配置，本文件不固定服务器路径或远程复制命令。构建产物不应提交到版本控制。

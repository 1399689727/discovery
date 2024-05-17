
cat /etc/discovery_test.ini

``` 

[app]

## 服务发现类
Netstat = `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|PrometheusAl|alertmana|promethe|beam.smp|erl"|grep -v "127.0.0.1"|awk '{print $7,$4}'|sed 's/:::/:/'|awk -F":" '{print $1,$NF}'|awk '{print $1,$NF}'|sort -k 1n -k2n`
JavaNetstat = `netstat -tlnp|grep java|grep -v "127.0.0.1"|awk '{print $7,$4}'|sed 's/:::/:/'|awk -F":" '{print $1,$NF}'|awk '{print $1,$NF}'|sort -k 1n -k2n`
JAVAFeature = apache-zookeeper:zookeeper|zoo.cfg:zookeeper|canal.properties:canal|canal_local.properties:canal|canal-admin:canal|otter_node:otter|kafkaServer:kafka|nacos:nacos

# db02告警群
Feishu = ed214aed-a865-4e14-9a33-0c939e3f4054
TimeFormat = 20060102
IP = 172.30.75.21

# DBA接口
# 接口：获取业务线、集群、用户名、密码等信息。拿不到 就记录到err_log，用于定期告警。

DBAURL = https://dba.tigerbrokers.net
DBATOKEN =

User = discover
Pwd = OkVfcMhWVjSyAF
ConnString = 172.30.65.241
Port = 3306
DB = dba

# 开关 switchOn: n9e|prom|both
SwitchOn = prom

[pro]

# prometheus
# 主配置文件 /etc/telegraf/telegraf.conf 由ansible部署。
# 中间件配置文件，由 discovery 生成
# /etc/telegraf/telegraf.d/telegraf.conf

PromeTelegrafConf = /etc/telegraf/telegraf.d/telegraf.conf
## 通用密码
MyUserPwd = zbxmonitor:::e7yungtztj7rcEaecMe
MgoUserPwd = zbxmonitor:::e7yungtztj7rcEaecMe
RabbitUserPwd = n9e_monitor:::vkwticsjya9KFhoewit1xdFFslbJjoaz


[n9e]

# n9e
N9eURL = https://n9e-cn.tigerbrokers.net
N9eTOKEN = acdbc1a1e4ac98f9ec21ba67f96079b5
N9eAGENT = /usr/local/n9e-agent/etc/port
N9eFREQUENCE = 30
N9eManualBranches = backup|mha
N9eBranches = cdc:2354|dm-master:2354|dm-worker:2354|pd-server:2354|tidb-server:2354|tikv-server:2354|codis-dashboard:2348|codis-fe:2348|codis-proxy:2348|codis-server:2348|redis-server:2353|redis-sentinel:2353|mongod:2351|canal:2349|otter:2495|zookeeper:2355|kafka:2634|mysqld:2352|haproxy:2350|alertmanager:2543|prometheus:2543|PrometheusAlert:2543|beam.smp:2633|nacos:2635
N9ePATH = db
N9eDBID = 2346

```

172.30.75.21
/usr/local/mongo/bin/mongo  --port 27020  -u root -p JLKDSJAASJGIHIQ23CVGF --authenticationDatabase admin
/usr/local/mongo/bin/mongo  --port 27021  -u root -p lhzq@123qwe --authenticationDatabase admin


cat telegraf.conf 备份

```
# Telegraf Configuration

# 输入插件 - MiddleWares

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:26379"
  [inputs.net_response.tags]
    db_category = "redis-sentinel"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:2181"
  [inputs.net_response.tags]
    db_category = "zookeeper"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:9092"
  [inputs.net_response.tags]
    db_category = "kafka"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:27017"
  [inputs.net_response.tags]
    db_category = "mongod"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "127.0.0.1:3308"
  [inputs.net_response.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:6380"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:26390"
  [inputs.net_response.tags]
    db_category = "redis-sentinel"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "127.0.0.1:3307"
  [inputs.net_response.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:15672"
  [inputs.net_response.tags]
    db_category = "beam.smp"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:7003"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:27018"
  [inputs.net_response.tags]
    db_category = "mongod"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:7002"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:7005"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:26385"
  [inputs.net_response.tags]
    db_category = "redis-sentinel"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:11080"
  [inputs.net_response.tags]
    db_category = "codis-proxy"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:6379"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "127.0.0.1:3311"
  [inputs.net_response.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "127.0.0.1:3309"
  [inputs.net_response.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:27019"
  [inputs.net_response.tags]
    db_category = "mongod"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:7004"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:6385"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "127.0.0.1:3310"
  [inputs.net_response.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:7000"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:6383"
  [inputs.net_response.tags]
    db_category = "codis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:6381"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:6382"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "127.0.0.1:3306"
  [inputs.net_response.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:6390"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "127.0.0.1:3312"
  [inputs.net_response.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:6384"
  [inputs.net_response.tags]
    db_category = "codis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:26382"
  [inputs.net_response.tags]
    db_category = "redis-sentinel"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.net_response]]
  protocol = "tcp"
  address = "172.30.75.21:7001"
  [inputs.net_response.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"


# 输入插件 - MySQL
# servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3308)/?tls=false"]

[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3308)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3307)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3311)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3309)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3310)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3306)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3312)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_category = "mysqld"
    db_cluster = "test"
    db_business_unit = "test"


# 输入插件 - Redis
# servers = ["tcp://:RXfvuz4Cwfsad1223@172.30.75.21:6379"]

[[inputs.redis]]
  servers = ["tcp://:njZOj7dn4Sm6wdc6@172.30.75.21:6380"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:ping001@172.30.75.21:7003"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:ping001@172.30.75.21:7002"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:lhzq@test@172.30.75.21:7005"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:RXfvuz4Cwfsad1223@172.30.75.21:6379"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:lhzq@test@172.30.75.21:7004"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:pingtai001@172.30.75.21:6385"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:pingtai001@172.30.75.21:7000"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:njZxj7dn6zS6wdc6@172.30.75.21:6381"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:tllfLyP9l0p1K4ty@172.30.75.21:6382"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:comtest00000123@172.30.75.21:6390"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:pingtai001@172.30.75.21:7001"]
  [inputs.redis.tags]
    db_category = "redis-server"
    db_cluster = "test"
    db_business_unit = "test"


# 输入插件 - Redis Sentinel
# servers = ["tcp://127.0.0.1:26379"]

[[inputs.redis_sentinel]]
servers = ["tcp://172.30.75.21:26379"]
  [inputs.redis_sentinel.tags]
    db_category = "redis-sentinel"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis_sentinel]]
servers = ["tcp://172.30.75.21:26390"]
  [inputs.redis_sentinel.tags]
    db_category = "redis-sentinel"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis_sentinel]]
servers = ["tcp://172.30.75.21:26385"]
  [inputs.redis_sentinel.tags]
    db_category = "redis-sentinel"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis_sentinel]]
servers = ["tcp://172.30.75.21:26382"]
  [inputs.redis_sentinel.tags]
    db_category = "redis-sentinel"
    db_cluster = "test"
    db_business_unit = "test"


# 输入插件 - Codis
# servers = ["tcp://:VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz@172.30.75.21:6383"]

[[inputs.redis]]
  servers = ["tcp://:VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz@172.30.75.21:6383"]
  [inputs.redis.tags]
    db_category = "codis-server"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.redis]]
  servers = ["tcp://:VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz@172.30.75.21:6384"]
  [inputs.redis.tags]
    db_category = "codis-server"
    db_cluster = "test"
    db_business_unit = "test"


# 输入插件 - MongoDB
#  servers = ["mongodb://zbxmonitor:e7yungtztj7rcEaecMe@127.0.0.1:27018/?connect=direct"]

[[inputs.mongodb]]
  servers = ["mongodb://zbxmonitor:e7yungtztj7rcEaecMe@172.30.75.21:27017/?connect=direct"]
  [inputs.mongodb.tags]
    db_category = "mongod"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.mongodb]]
  servers = ["mongodb://zbxmonitor:e7yungtztj7rcEaecMe@172.30.75.21:27018/?connect=direct"]
  [inputs.mongodb.tags]
    db_category = "mongod"
    db_cluster = "test"
    db_business_unit = "test"

[[inputs.mongodb]]
  servers = ["mongodb://zbxmonitor:e7yungtztj7rcEaecMe@172.30.75.21:27019/?connect=direct"]
  [inputs.mongodb.tags]
    db_category = "mongod"
    db_cluster = "test"
    db_business_unit = "test"


# 输入插件 - RabbitMQ
# url = "http://172.30.75.21:15672"

[[inputs.rabbitmq]]
  url = "http://172.30.75.21:15672"
  username = "n9e_monitor"
  password = "vkwticsjya9KFhoewit1xdFFslbJjoaz"
  [inputs.rabbitmq.tags]
    db_category = "beam.smp"
    db_cluster = "test"
    db_business_unit = "test"


# 输入插件 - Zookeeper
# servers = ["172.30.75.21:2181"]

[[inputs.zookeeper]]
  servers = [ "172.30.75.21:2181" ]
  [inputs.zookeeper.tags]
    db_category = "zookeeper"
    db_cluster = "test"
    db_business_unit = "test"

```



## 172.30.65.36

./discovery


2735/redis-server 6379
2735/redis-server 6379
2788/redis-sentinel 11000
8907/mongod 27017
21373/mysqld 3306

ServiceMap: map[mongod:0 mysqld:0 redis-sentinel:0 redis-server:0]


/etc/discovery.ini

```

[app]

## 服务发现类
Netstat = `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|PrometheusAl|alertmana|promethe|beam.smp|erl"|grep -v "127.0.0.1"|awk '{print $7,$4}'|sed 's/:::/:/'|awk -F":" '{print $1,$NF}'|awk '{print $1,$NF}'|sort -k 1n -k2n`
JavaNetstat = `netstat -tlnp|grep java|grep -v "127.0.0.1"|awk '{print $7,$4}'|sed 's/:::/:/'|awk -F":" '{print $1,$NF}'|awk '{print $1,$NF}'|sort -k 1n -k2n`
JAVAFeature = apache-zookeeper:zookeeper|zoo.cfg:zookeeper|canal.properties:canal|canal_local.properties:canal|canal-admin:canal|otter_node:otter|kafkaServer:kafka|nacos:nacos

Feishu = b822efda-3641-4469-acb1-f3ec87204143
TimeFormat = 20060102
IP = 172.30.65.36

# DBA接口
# 接口：获取业务线、集群、用户名、密码等信息。拿不到 就记录到err_log，用于定期告警。

DBAURL = https://dba.tigerbrokers.net
DBATOKEN =

User = discover
Pwd = OkVfcMhWVjSyAF
ConnString = 172.30.65.241
Port = 3306
DB = dba

# 开关 switchOn: n9e|prometheus|both
SwitchOn = n9e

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
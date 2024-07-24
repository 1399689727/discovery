
## codis

10.68.37.168
10.68.37.169
10.68.37.170

``` 

etcdctl --endpoints=172.30.65.37:2379 get /db/prod/10.68.37.170

etcdctl --endpoints=172.30.65.37:2379 put /db/prod/10.68.37.170 '{
      "id": 0,
      "name": "10.68.37.170",
      "hostname": "10.68.37.170",
      "desc": "test",
      "businessunit_one": "db",
      "zone": "test",
      "ops": "larrySun",
      "dev": "larrySun",
      "env": "prod",
      "server_ip": null,
      "license": "Default",
      "monitor": "True",
      "host_m": "False",
      "os_type": "vm",
      "os_version": "7.3",
      "os": "Centos",
      "app_name": [
      ],
      "add_date": "2022-10-18 11:01",
      "mod_date": "2023-11-01 04:58",
      "instance_id": "i-j6c54tyfku55j7k12p40",
      "region": "cn",
      "has_db": "False"
  }'
  

```



INFO[0000] 985:::kafka
INFO[0000] 12223:::nacos

INFO[0000] 9768:::codis-server      + 
INFO[0000] 10580:::redis-sentinel   +
INFO[0000] 4564:::beam.smp          +
INFO[0000] 2046:::zookeeper         +
INFO[0000] 8588:::codis-proxy
INFO[0000] 9815:::codis-server
INFO[0000] 7727:::codis-dashboard
INFO[0000] 8103:::codis-fe


```

[root@v031.alihy.db.tiger ~]# cat /etc/telegraf/telegraf.d/telegraf.conf
# Telegraf Configuration

# 输入插件 - MiddleWares

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:15672"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "beam.smp"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:6379"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "codis-server"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:11081"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "codis-proxy"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:7848"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "nacos"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:26379"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "redis-sentinel"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:6380"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "codis-server"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:9717"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "kafka"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:9091"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "codis-fe"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:2181"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "zookeeper"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.net_response]]
  protocol = "tcp"
  address = "10.68.37.168:18081"
  [inputs.net_response.tags]
    db_important = "2"
    db_category = "codis-dashboard"
    db_cluster = "test36"
    db_business_unit = "test36"


# 输入插件 - MySQL
# servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3308)/?tls=false"]


# 输入插件 - Redis
# servers = ["tcp://:RXfvuz4Cwfsad1223@172.30.75.21:6379"]


# 输入插件 - Redis Sentinel
# servers = ["tcp://127.0.0.1:26379"]

[[inputs.redis_sentinel]]
servers = ["tcp://10.68.37.168:26379"]
  [inputs.redis_sentinel.tags]
    db_important = "2"
    db_category = "redis-sentinel"
    db_cluster = "test36"
    db_business_unit = "test36"


# 输入插件 - Codis
# servers = ["tcp://:VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz@172.30.75.21:6383"]

[[inputs.redis]]
  servers = ["tcp://:lhzq@123qwe@10.68.37.168:6379"]
  [inputs.redis.tags]
    db_important = "2"
    db_category = "codis-server"
    db_cluster = "test36"
    db_business_unit = "test36"

[[inputs.redis]]
  servers = ["tcp://:lhzq@123qwe@10.68.37.168:6380"]
  [inputs.redis.tags]
    db_important = "2"
    db_category = "codis-server"
    db_cluster = "test36"
    db_business_unit = "test36"


# 输入插件 - MongoDB
#  servers = ["mongodb://zbxmonitor:e7yungtztj7rcEaecMe@127.0.0.1:27018/?connect=direct"]


# 输入插件 - RabbitMQ
# url = "http://172.30.75.21:15672"

[[inputs.rabbitmq]]
  url = "http://10.68.37.168:15672"
  username = "n9e_monitor"
  password = "vkwticsjya9KFhoewit1xdFFslbJjoaz"
  [inputs.rabbitmq.tags]
    db_important = "2"
    db_category = "beam.smp"
    db_cluster = "test36"
    db_business_unit = "test36"


# 输入插件 - Zookeeper
# servers = ["172.30.75.21:2181"]

[[inputs.zookeeper]]
  servers = [ "10.68.37.168:2181" ]
  [inputs.zookeeper.tags]
    db_important = "2"
    db_category = "zookeeper"
    db_cluster = "test36"
    db_business_unit = "test36"

```

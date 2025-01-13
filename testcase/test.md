

## test
mysql
5.7
# 10.9.10.35:3307(qw)
# 10.9.10.26:3307(qw)
# 10.9.10.27:3307(qw)
8.0
10.68.9.42(hy)

redis
5
# 10.9.10.18:26379(qw)
# 10.9.10.19:26379(qw)
# 10.9.10.114:26379(jja)
# 10.9.10.113:26379(jja)
# 172.31.223.31:26379(alihk)
10.9.10.19:6379(qw)
10.9.10.113:6379(jja)
10.9.10.114:6379(jja)
10.9.10.18:6379(qw)
7
10.68.8.146(hy)

codis
10.68.37.168
10.68.37.169
10.68.37.170

mq
mq-omni-tbnz-jja-new
# 10.9.10.132:5673(jja)
# 10.9.10.133:5673(jja)
# 10.9.10.134:5673(jja)

kafka

zk
10.9.10.132:2182(jja)
10.9.10.133:2182(jja)
10.9.10.134:2182(jja)


nacos
172.30.75.37
etcd
172.30.65.37
canal
10.68.36.119
10.68.37.184

otter

mongodb
172.30.65.37
172.30.75.22
172.30.75.23

172.30.65.36





etcd注册

``` 
10.68.36.119 
10.68.37.184

etcdctl --endpoints=172.30.65.37:2379 put /db/prod/10.68.37.184 '{
    "id": 0,
    "name": "10.68.37.184",
    "hostname": "10.68.37.184",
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

## telegraf

[[outputs.file]]
files = ["stdout"]


[[outputs.prometheus_client]]
  ## Address to listen on.
  listen = ":9273"

/usr/bin/telegraf -config /etc/telegraf/telegraf.conf -config-directory /etc/telegraf/telegraf.d

systemctl restart telegraf
systemctl stop telegraf
systemctl status telegraf

systemctl status telegraf -l

## category

ps -ef|grep mysqld
3306
3307
3308
3310
3311
3312    

``` 

[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(172.30.65.37:3312)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_important = "2"
    db_category = "mysqld"
    db_cluster = "test36"
    db_business_unit = "test36"
    
    
[[inputs.mysql]]
  servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(172.30.65.37:3312)/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_important = "2"
    db_category = "mysqld"
    db_cluster = "test36"
    db_business_unit = "test36"
    
[[inputs.elasticsearch]]
  ## specify a list of one or more Elasticsearch servers
  ## you can add username and password to your url to use basic authentication:
  ## servers = ["http://user:pass@localhost:9200"]
  servers = ["http://elastic:uimjNYMFZwjSVGqJjZAo@172.30.64.44:9200"]


/usr/bin/telegraf -config /etc/telegraf/telegraf.conf -config-directory /etc/telegraf/telegraf.d --test --input-filter elasticsearch

/usr/bin/telegraf -config /etc/telegraf/telegraf.conf -config-directory /etc/telegraf/telegraf.d --test --input-filter prometheus
      
      
```

### super权限太高，需要限制

GRANT SELECT, PROCESS,SHOW DATABASES, SUPER, REPLICATION CLIENT ON *.* TO 'zbxmonitor'@'%' identified by PASSWORD'*FCF2447F7AC0D5C6E35EE3D64452E579A1D802C0';
flush privileges;

### 去掉super权限

GRANT SELECT, PROCESS,SHOW DATABASES, REPLICATION CLIENT ON *.* TO 'zbxmonitor'@'%' identified by PASSWORD'*FCF2447F7AC0D5C6E35EE3D64452E579A1D802C0';
flush privileges;


mysql -uzbxmonitor -pe7yungtztj7rcEaecMe -h172.30.65.37 -P3306 information_schema  -e "select 1"

logfile = "/var/log/message"


	MiddleWares     []MiddleWare
	MySQLs   	    []MySQL
	Redises	    	[]RedisServer
	CodisServeres   []CodisServer
	RedisSentinels  []RedisSentinel
	Mongos 		    []Mongo
	RabbitMQs       []RabbitMQ
	Zookeepers      []Zookeeper
	Nacoses         []Nacos
	Etcds           []ETCD
	Canals          []CanalServer
	Elastics        []ElasticSearch

mysql_aborted_clients{ident="172.30.65.37"}
redis_active_defrag_hits{ident="172.30.65.37"}
redis_sentinel_clients{ident="172.30.65.37"}
mongodb_active_reads{ident="172.30.65.37"}
etcd_cluster_version{ident="172.30.65.37"}

rabbitmq_node_disk_free{ident="172.30.65.37"}
zookeeper_avg_latency{host="172.30.65.37"}
nacos_monitor{host="172.30.75.37"}
etcd_cluster_version{ident="172.30.65.37"}
canal_instance{host="172.30.65.37"}
elasticsearch_breakers_accounting_estimated_size_in_bytes{ident="172.30.64.44"}

redis-cli -h 172.30.65.37 -p 6383 -a 'VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz'

codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|PrometheusAl|alertmana|promethe|beam.smp|erl
apache-zookeeper:zookeeper|zoo.cfg:zookeeper|canal.properties:canal-server|canal_local.properties:canal-server|canal-admin:canal-admin|otter_node:otter|kafkaServer:kafka|nacos:nacos

es
172.30.64.44
172.30.64.45
172.30.64.46

kafka

10.68.37.168:2181(alihy)
10.68.37.169:2181(alihy)
10.68.37.170:2181(alihy)
10.68.37.168:9092(alihy)
10.68.37.169:9092(alihy)
10.68.37.170:9092(alihy)

curl -u elastic:uimjNYMFZwjSVGqJjZAo http://172.30.64.46:9200/_cat/nodes

curl -u zbxmonitor:e7yungtztj7rcEaecMe http://172.30.64.44:9200/_cat/nodes
curl -u zbxmonitor:xxx http://172.30.64.44:9200/_cat/nodes

codis / canal / nacos / es / etcd


``` 
[[inputs.elasticsearch]]
## specify a list of one or more Elasticsearch servers
## you can add username and password to your url to use basic authentication:
## servers = ["http://user:pass@localhost:9200"]
servers = ["http://elastic:uimjNYMFZwjSVGqJjZAo@172.30.64.44:9200"]
```

172.30.65.37

curl http://172.31.177.46:2381/metrics
curl http://172.30.65.37:2381/metrics

rabbitmq

curl -u n9e_monitor:vkwticsjya9KFhoewit1xdFFslbJjoaz 172.30.65.37:15672/api/overview

curl -u n9e_monitor:vkwticsjya9KFhoewit1xdFFslbJjoaz 10.68.37.168:15672/api/overview

```




                support   10.68.37.168     10.68.37.169 10.68.37.170                                     172.30.65.37      172.30.75.22  172.30.75.23
mysql                                                                10.68.36.119(ok) 10.68.37.184(ok)   172.30.65.37(ok)  172.30.75.22  172.30.75.23
redis                                                                                                    172.30.65.37(ok)  172.30.75.22  172.30.75.23
codis                     10.68.37.168(ok) 10.68.37.170                                                  172.30.65.37(ok)  172.30.75.22  172.30.75.23
codis-proxy                                                                                              172.30.65.37      172.30.75.22  172.30.75.23
codis-dashboard                                                                                                                          172.30.75.23
codis-fe                                                                                                                                 172.30.75.23
tidb生态          xx
rabbitmq                  10.68.37.168(ok) 10.68.37.169 10.68.37.170                                     172.30.65.37(ok)  172.30.75.22  172.30.75.23
kafka            xx       10.68.37.168                                                                   172.30.65.37      172.30.75.22  172.30.75.23
zookeeper                 10.68.37.168(ok) 10.68.37.169 10.68.37.170                                     172.30.65.37(ok)  172.30.75.22  172.30.75.23
nacos                     10.68.37.168(ok) 10.68.37.169 10.68.37.170
etcd             xx
canal-server                                                         10.68.36.119(ok) 10.68.37.184(ok)   172.30.65.37(ok)
canal-admin                                                          10.68.36.119(ok)                    172.30.65.37 
otter            xx 
mongodb                                                                                                  172.30.65.37(ok)
elasticsearch                                                                                                                                          172.30.64.44 172.30.64.45 172.30.64.46

```

## json

存集群、业务线信息
对比差异



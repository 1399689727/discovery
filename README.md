#### etcd

写入etcd，



/data0/scripts/install/discovery/discovery update

#### 参数：


-c 是否强制，
默认为0
// 0 select
// 1 update
// 2 force
// 3 clean

```
go run main.go -c 0

 ```

注意：为避免配置文件相对路径，配置文件放到/etc/discovery.ini


## 组件


### 未完成

cloudwatch
cloudwathc_metrics_streams
kafka_consumer
ceph
clickhouse

### 已完成

mysql
redis
mongo
zookeeper
rabbitmq
canal
elasticSearch
etcd
elasticSearch_query废弃




## 功能描述


范围
1，依赖n9e，支持codis、redis、mysql、mongo、haproxy、tidb、kafka、zookeeper等。  
2，我们只自动维护db的分支。别的分支不维护。比如：omnibus单独维护的db机器列表。
3，mha和backup server需要手工维护。

功能  
1，自动维护数据库端口的存活，并告警。   
2，自动维护N9E DB主分支下各个数据库类型的子分支。   
 
20220915
新增kafka、rabbitmq、nacos
调整: 单个服务实例多端口只选择最小端口告警。

haproxy
port: 3310 service: haproxy pid: 2854 
port: 6380 service: haproxy pid: 2854
port: 8888 service: haproxy pid: 2854

zk
239374/java 2181
239374/java 24499

1，选择服务实例的最小端口：以hapoxy为例，如果代理多个后端修改其中的几个，可能不触发告警；
2，选择服务实例的所有端口；zk如果重启最大端口可能改变24499，那就需要手工重新刷新n9e注册，否则会触发告警；告警会更频繁；
哪一个更符合告警预期啊？


## 编译


export GOOS=linux  
export GOARCH=amd64  
go build main.go  
mv main discovery
scp discovery root@172.30.65.37:/tmp

37
scp discovery root@172.31.223.112:/tmp


systemctl status telegraf


## bug fix


curl https://n9e-cn.tigerbrokers.net

canal:

11111端口没有监控；

old

172.29.49.106
172.31.49.28


## 原理

#### 非java项目

[root@hk-qw-9-10-13 ~]# cat /proc/119830/status|grep Name
Name:	pd-server
[root@hk-qw-9-10-13 ~]# cat /proc/119830/status|grep Name|awk '{print $NF}'
pd-server

netstat -tlnp|grep beam.smp

tcp        0      0 0.0.0.0:15672           0.0.0.0:*               LISTEN      17030/beam.smp
tcp        0      0 0.0.0.0:25672           0.0.0.0:*               LISTEN      17030/beam.smp
tcp6       0      0 :::5672                 :::*                    LISTEN      17030/beam.smp

cat /proc/17030/status|grep Name
[root@jja-vm-8-22-63 ~]# cat /proc/17030/status|grep Name
Name:	beam.smp

cdc:2354|dm-master:2354|dm-worker:2354|pd-server:2354|tidb-server:2354|tikv-server:2354|codis-dashboard:2348|codis-fe:2348|codis-proxy:2348|codis-server:2348|redis-server:2353|redis-sentinel:2353|mongod:2351|canal:2349|otter:2495|zookeeper:2355|mysqld:2352|haproxy:2350|alertmanager:2543|prometheus:2543|PrometheusAlert:2543|beam.smp:2633

#### java项目

netstat -tlnp|grep java|grep -v "127.0.0.1"|awk '{print $7,$4}'|sed 's/:::/:/'|awk -F":" '{print $1,$NF}'|awk '{print $1,$NF}'|sort -k2n

241996/java 2181
241996/java 2888
241996/java 3888
173359/java 9092
173359/java 9999
173359/java 35220
241996/java 38387
173359/java 45778

ps -ef|grep -v grep|grep 173359

apache-zookeeper:zookeeper|canal.properties:canal|otter_node:otter|kafkaServer:kafka


172.30.65.35
172.30.65.36
172.30.65.37


中午liuchen找过来了，倾向于短期用redisearch，长期用milvus。 我跟guoying沟通，协调资源支持。
milvus
1，是云原生的数据库。
2，需依赖k8s、并只需要k8s支持持久化存储ceph，guoying团队对ceph for k8s的也需要学习。
3，看看运维形式是啥样的。

k总， 
yanhui的nacos的需求昨天也细聊了，是chenjian的调研，他们内部认可了。行情、ams、guoping都准备用来做Dubbo3使用nacos作为服务发现组件。(gupping和行情之前已经部分再用了)
时间上应该是充裕的，给了一个Q的时间我们去学习。 类似这种技术需求从业务角度是合理的，就看运维这边是否有人力能支持。
如果制度上有评审能帮我们挡一些需求（之前主要是我自己在挡需求），类似重大工单那种就行了。

//conn, err := amqp.Dial("amqp://n9e_monitor:vkwticsjya9KFhoewit1xdFFslbJjoaz@172.30.65.67:5672/")

20230518

1，目前看只能实现delete_create，这样服务服务挂掉后，挂掉服务的配置信息就会自动清掉。会是大问题。
2，需要测试v3是否正常；
3，需要跟zhangsai对接文件放到哪儿；

20230522

1，n9e v5增加增量生成telegraf.conf配置文件。[查询、增量、删除、全量]





// dba 接口：
// register ip to etcd, so prometheus can discover it

// dba 接口2：
// send current alive serivces to dba platform so that it can check services status.
// and get cluster business unit info
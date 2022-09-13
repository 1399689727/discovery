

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

#### 功能描述：  

范围
1，依赖n9e，支持codis、redis、mysql、mongo、haproxy、tidb、kafka、zookeeper等。  
2，我们只自动维护db的分支。别的分支不维护。比如：omnibus单独维护的db机器列表。
3，mha和backup server需要手工维护。

功能  
1，自动维护数据库端口的存活，并告警。   
2，自动维护N9E DB主分支下各个数据库类型的子分支。   
 
 

#### 编译


export GOOS=linux  
export GOARCH=amd64  
go build main.go  


#### bug fix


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
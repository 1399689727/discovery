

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

#### 记录ip和instance的映射关系

CREATE TABLE `ip_instance_mapping` (
`ID` int(11) NOT NULL AUTO_INCREMENT,
`HOST` varchar(20) DEFAULT NULL,
`PID` int(11) DEFAULT NULL,
`SERVICE` varchar(30) DEFAULT NULL,
`PORT` int(11) DEFAULT NULL,
PRIMARY KEY (`ID`),
UNIQUE KEY `ind_ip_instance_mapping_01` (`HOST`,`PID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8

https://www.cnblogs.com/rickiyang/p/11074180.html

DB, _ := sql.Open("mysql", "root:123456@tcp(127.0.0.1:3306)/test")
//设置数据库最大连接数
DB.SetConnMaxLifetime(100)
//设置上数据库最大闲置连接数
DB.SetMaxIdleConns(10)
//验证连接
if err := DB.Ping(); err != nil {
fmt.Println("open database fail")
return
}
fmt.Println("connnect success")


CREATE USER 'discover'@'%' IDENTIFIED BY 'OkVfcMhWVjSyAF#';
GRANT SELECT, INSERT, UPDATE, DELETE ON `dba`.`ip_instance_mapping` TO 'discover'@'%';


UPDATE discover
SET password = PASSWORD('newpasswd')
WHERE user = 'dbadmin' AND
host = 'localhost';


//更多请阅读：https://www.yiibai.com/mysql/changing-password.html



python3.6 create_operation.py -host 172.30.65.241:3306 -user "discover" -pwd "" -type "dml" -dbs "dba" -tabs "ip_instance_mapping" -ips '%' -is_print 0




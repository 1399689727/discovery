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
mv main discovery
scp discovery root@172.30.65.37:/tmp

37
scp discovery root@172.31.223.112:/tmp


systemctl status telegraf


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


CREATE USER 'discover'@'%' IDENTIFIED BY 'OkVfcMhWVjSyAF';
GRANT SELECT, INSERT, UPDATE, DELETE ON `dba`.`ip_instance_mapping` TO 'discover'@'%';


UPDATE discover
SET password = PASSWORD('newpasswd')
WHERE user = 'dbadmin' AND
host = 'localhost';


//更多请阅读：https://www.yiibai.com/mysql/changing-password.html



Request URL: https://n9e-cn.tigerbrokers.net/api/ams-ce/hosts/tenant
Request Method: PUT

{tenant: "inner", ids: [4262]}
ids
:
[4262]
tenant
:
"inner"


{err: ""}
err
:
""




Request URL: https://n9e-cn.tigerbrokers.net/api/ams-ce/hosts/search?batch=172.31.223.112&field=ident&limit=10&p=1
Request Method: GET

batch: 172.31.223.112
field: ident
limit: 10
p: 1


fatal: [10.7.10.11]: FAILED! => {"changed": true, "cmd": "/data0/scripts/install//discovery/discovery update_force", "delta": "0:00:00.307405",
"end": "2023-03-16 08:50:25.399415", "msg": "non-zero return code", "rc": 2, "start": "2023-03-16 08:50:25.092010", 

"stderr": "panic: runtime error: index out of range [0] with length 0\n\ngoroutine 1 [running]:\ndiscovery/app/n9ev3.(*Query).Run(0xc0001d9d08)\n\t

/Users/wecash/go/discovery/app/n9ev3/branch.go:178 
+0xbcf\ndiscovery/app.(*Discovery).N9eV3(0xc0001479a0)\n\t/Users/wecash/go/discovery/app/app.go:235 +0x5ea\ndiscovery/app.(*Discovery).Run(0xc0001479a0)\n\t/Users/wecash/go/discovery/app/app.go:110 +0xaf\nmain.main()\n\t/Users/wecash/go/discovery/main.go:79 +0x6dd", "stderr_lines": ["panic: runtime error: index out of range [0] with length 0", "", "goroutine 1 [running]:", "discovery/app/n9ev3.(*Query).Run(0xc0001d9d08)", "\t/Users/wecash/go/discovery/app/n9ev3/branch.go:178 +0xbcf", "discovery/app.(*Discovery).N9eV3(0xc0001479a0)", "\t/Users/wecash/go/discovery/app/app.go:235 +0x5ea", "discovery/app.(*Discovery).Run(0xc0001479a0)", "\t/Users/wecash/go/discovery/app/app.go:110 +0xaf", "main.main()", "\t/Users/wecash/go/discovery/main.go:79 +0x6dd"], "stdout": "***************env and ip*********************\nenv: gz \nip: 10.7.10.11\nport: 3306 service: mysqld len(service): 6 pid: 20590\nport: 3307 service: mysqld len(service): 6 pid: 156086\n\u001b[0;90m[2023-03-16.08:50:25.187187]\u001b[0m \u001b[0;32m INFO\u001b[0m ana.PidServicePortMap:map[156086:::mysqld:[3307] 20590:::mysqld:[3306]]\nServiceMap: map[156086:0 20590:0]\n***************db port monitor*********************\n/bin/rm -f /usr/local/n9e-agent/etc/port/*\n/bin/mkdir -p /usr/local/n9e-agent/etc/port\n/bin/echo 'mysqld' > /usr/local/n9e-agent/etc/port/30_3306\n/bin/echo 'mysqld' > /usr/local/n9e-agent/etc/port/30_3307\nresult: {[{559 B8BKV53 10.7.10.11 10.7.10.11 hk-qw-0-11 [db-marketing]:qw-market-10.7.10.245:3307(m),qw-message-10.7.10.244:3306(m) 48 125Gi 5078Gi physical 1678927146 inner}] }\n***************old mount list*********************\ndb.path: inner.db.mysql db.id: 2352\ndelete node_id 2352\n***************new mount list*********************", "stdout_lines": ["***************env and ip*********************", "env: gz ", "ip: 10.7.10.11", "port: 3306 service: mysqld len(service): 6 pid: 20590", "port: 3307 service: mysqld len(service): 6 pid: 156086", "\u001b[0;90m[2023-03-16.08:50:25.187187]\u001b[0m \u001b[0;32m INFO\u001b[0m ana.PidServicePortMap:map[156086:::mysqld:[3307] 20590:::mysqld:[3306]]", "ServiceMap: map[156086:0 20590:0]", "***************db port monitor*********************", "/bin/rm -f /usr/local/n9e-agent/etc/port/*", "/bin/mkdir -p /usr/local/n9e-agent/etc/port", "/bin/echo 'mysqld' > /usr/local/n9e-agent/etc/port/30_3306", "/bin/echo 'mysqld' > /usr/local/n9e-agent/etc/port/30_3307", "result: {[{559 B8BKV53 10.7.10.11 10.7.10.11 hk-qw-0-11 [db-marketing]:qw-market-10.7.10.245:3307(m)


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
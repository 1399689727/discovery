

## mysql监控账号连接不上没有告警。(20240531 fix)

mysql -uzbxmonitor -p'e7yungtztj7rcEaecMe' -h172.30.65.37 -P3316

## [agent] Error writing to outputs.influxdb: could not write any address

``` 
禁用，并重启
# [[outputs.influxdb]]

```

日志 

```

[inputs.mysql] Error in plugin: Error 1045: Access denied for user 'zbxmonitor'@'172.30.65.37' (using password: YES)

systemctl status telegraf

May 31 11:21:10 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:10Z E! [outputs.influxdb] When writing to [http://localhost:8086]: failed doing req: Post "http://localhost:8086/write?db=telegraf":...ection refused
May 31 11:21:10 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:10Z E! [agent] Error writing to outputs.influxdb: could not write any address
May 31 11:21:19 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:19Z E! [outputs.influxdb] When writing to [http://localhost:8086]: failed doing req: Post "http://localhost:8086/write?db=telegraf":...ection refused
May 31 11:21:19 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:19Z E! [agent] Error writing to outputs.influxdb: could not write any address
May 31 11:21:20 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:20Z E! [inputs.mysql] Error in plugin: Error 1045: Access denied for user 'zbxmonitor'@'172.30.65.37' (using password: YES)
May 31 11:21:20 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:20Z W! [outputs.influxdb] Metric buffer overflow; 1090 metrics have been dropped
May 31 11:21:20 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:20Z E! [outputs.influxdb] When writing to [http://localhost:8086]: failed doing req: Post "http://localhost:8086/write?db=telegraf":...ection refused
May 31 11:21:20 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:20Z E! [agent] Error writing to outputs.influxdb: could not write any address
May 31 11:21:29 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:29Z E! [outputs.influxdb] When writing to [http://localhost:8086]: failed doing req: Post "http://localhost:8086/write?db=telegraf":...ection refused
May 31 11:21:29 gz-vm-30-65-37 telegraf[13578]: 2024-05-31T03:21:29Z E! [agent] Error writing to outputs.influxdb: could not write any address
Hint: Some lines were ellipsized, use -l to show in full.

```

## 172.30.65.37 n9ev3的注册丢失 ( 20240531 ) 

n9e
./discovery update_force

***************old mount list*********************
db.path: inner.test.db_mysql db.id: 514
db.path: inner.db.haproxy db.id: 2350
db.path: inner.db.mongo db.id: 2351
db.path: inner.db.mysql db.id: 2352
db.path: inner.db.redis db.id: 2353
db.path: inner.db.prometheus db.id: 2543
delete node_id 2350
delete node_id 2351
delete node_id 2352
delete node_id 2353
delete node_id 2543
***************new mount list*********************
db.path: inner.test.db_mysql db.id: 514


## 10.68.37.168

8588:::codis-proxy [11081 19001]
9768:::codis-server [6379]                  +
8103:::codis-fe [9091]
9815:::codis-server [6380]                  +
10580:::redis-sentinel [26379]              +
7727:::codis-dashboard [18081]
2657:::kafka_exporter [3002]                +
985:::kafka [3012 9092 9999 16943 28677]
4564:::beam.smp [5672 15672 25672]          +
2046:::zookeeper [2181 3888 29759]          +
12223:::nacos [7848 8848 9848 9849]         +
{10.68.37.168 2181 zookeeper test36 test36 2}
{10.68.37.168 9091 codis-fe test36 test36 2}
{10.68.37.168 9092 kafka test36 test36 2}
{10.68.37.168 18081 codis-dashboard test36 test36 2}
{10.68.37.168 15672 beam.smp test36 test36 2}
{10.68.37.168 19001 codis-proxy test36 test36 2}
{10.68.37.168 8848 nacos test36 test36 2}
{10.68.37.168 6380 codis-server test36 test36 2}
{10.68.37.168 6379 codis-server test36 test36 2}
{10.68.37.168 3002 kafka_exporter test36 test36 2}
{10.68.37.168 26379 redis-sentinel test36 test36 2}
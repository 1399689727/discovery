

## 貌似没有按pid排序，不知道算不算bug

```

[root@gz-vm-30-65-37 discovery]# go run main.go
***************env and ip*********************
env: gz
ip: 172.30.65.37
port: 3306 service: mysqld pid: 28519
port: 3310 service: haproxy pid: 2854
port: 6380 service: haproxy pid: 2854
port: 6381 service: redis-server pid: 13762
port: 6381 service: redis-server pid: 13762
port: 8888 service: haproxy pid: 2854
port: 11000 service: redis-sentinel pid: 3679
port: 27017 service: mongod pid: 29059
category.N9eMap:  map[haproxy:0 mongod:0 mysqld:0 redis-sentinel:0 redis-server:0]
instance_map map[2854:haproxy.8888 3679:redis-sentinel.11000 13762:redis-server.6381 28519:mysqld.3306 29059:mongod.27017]
category.N9eMap:  map[haproxy:0 mongod:0 mysqld:0 redis-sentinel:0 redis-server:0]
instance_map map[]
***************db port monitor*********************
***************old mount list*********************
db.path: inner.test.db_mysql db.id: 514
db.path: inner.db.haproxy db.id: 2350
db.path: inner.db.mongo db.id: 2351
db.path: inner.db.mysql db.id: 2352
db.path: inner.db.redis db.id: 2353
***************new mount list*********************
db.path: inner.test.db_mysql db.id: 514
db.path: inner.db.haproxy db.id: 2350
db.path: inner.db.mongo db.id: 2351
db.path: inner.db.mysql db.id: 2352
db.path: inner.db.redis db.id: 2353
panic: sql: unknown driver "mysql" (forgotten import?)

goroutine 1 [running]:
git.tigerbrokers.net/sunlong/discovery/monitor.(*N9e).UpdateDB(0xc000165e18, 0x0, 0x0)
/root/discovery/monitor/my.go:15 +0xb85
git.tigerbrokers.net/sunlong/discovery/monitor.(*N9e).Run(0xc000165e18, 0x0, 0xc0001b2360, 0xc0001b2390)
/root/discovery/monitor/run.go:94 +0x87
main.main()
/root/discovery/main.go:42 +0x465
exit status 2

```
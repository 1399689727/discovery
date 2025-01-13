***************env and ip*********************
env: gz
ip: 172.30.65.36
port: 6379 service: redis-server len(service): 12 pid: 2735
port: 6379 service: redis-server len(service): 12 pid: 2735
port: 11000 service: redis-sentinel len(service): 14 pid: 2788
port: 3306 service: mysqld len(service): 6 pid: 4346
port: 27017 service: mongod len(service): 6 pid: 8907
port: 9104 service: mysqld_exporter len(service): 15 pid: 22337
port: 35581 java_service: kafka pid: 10322
category.N9eMap:  map[kafka:0 mongod:0 mysqld:0 mysqld_exporter:0 redis-sentinel:0 redis-server:0]
category.InstanceMap map[2735:redis-server:::6379 2788:redis-sentinel:::11000 4346:mysqld:::3306 8907:mongod:::27017 10322:kafka:::35581 22337:mysqld_exporter:::9104]
***************db port monitor*********************
/bin/echo 'kafka' > /usr/local/n9e-agent/etc/port/30_35581
/bin/echo 'mysqld' > /usr/local/n9e-agent/etc/port/30_3306
/bin/echo 'mongod' > /usr/local/n9e-agent/etc/port/30_27017
/bin/echo 'mysqld_exporter' > /usr/local/n9e-agent/etc/port/30_9104
/bin/echo 'redis-server' > /usr/local/n9e-agent/etc/port/30_6379
/bin/echo 'redis-sentinel' > /usr/local/n9e-agent/etc/port/30_11000
***************old mount list*********************
db.path: inner.test.db_mysql db.id: 514
db.path: inner.test.db_redis db.id: 515
db.path: inner.db.mongo db.id: 2351
db.path: inner.db.mysql db.id: 2352
db.path: inner.db.redis db.id: 2353
db.path: inner.db.mha db.id: 2630
db.path: inner.db.kafka db.id: 2634
add url: https://n9e-cn.tigerbrokers.net/api/rdb/node/2634/resources/bind
add url: https://n9e-cn.tigerbrokers.net/api/rdb/node/2353/resources/bind
add url: https://n9e-cn.tigerbrokers.net/api/rdb/node/2352/resources/bind
add url: https://n9e-cn.tigerbrokers.net/api/rdb/node/2351/resources/bind
***************new mount list*********************
db.path: inner.test.db_mysql db.id: 514
db.path: inner.test.db_redis db.id: 515
db.path: inner.db.mongo db.id: 2351
db.path: inner.db.mysql db.id: 2352
db.path: inner.db.redis db.id: 2353
db.path: inner.db.mha db.id: 2630
db.path: inner.db.kafka db.id: 2634
delete rows: 6
insert into ip_instance_mapping(host, pid, service, port) values ('172.30.65.36', 4346,'mysqld',3306),('172.30.65.36', 8907,'mongod',27017),('172.30.65.36', 22337,'mysqld_exporter',9104),('172.30.65.36', 2735,'redis-server',6379),('172.30.65.36', 2788,'redis-sentinel',11000),('172.30.65.36', 10322,'kafka',35581)
update rows: 6
[root@gz-vm-30-65-37 ~]# cat /etc/discovery_tag
{
"11000": {
"cluster": "sen-infra-gz",
"bu": "infra",
"important": 2
},
"2379": {
"cluster": "unknown",
"bu": "unknown",
"important": 99
},
"27017": {
"cluster": "mgo-sec-gz",
"bu": "security",
"important": 3
},
"3306": {
"cluster": "sql-infra-dba",
"bu": "infra",
"important": 3
},
"3310": {
"cluster": "unknown",
"bu": "unknown",
"important": 99
},
"6381": {
"cluster": "rds-infra-gz",
"bu": "infra",
"important": 2
},
"9090": {
"cluster": "unknown",
"bu": "unknown",
"important": 99
}
}
[root@gz-vm-30-65-37 ~]# cat /etc/discovery_service
{
"10200:::prometheus": 9090,
"20147:::redis-server": 6381,
"22447:::etcd": 2379,
"25412:::mongod": 27017,
"2781:::haproxy": 3310,
"3679:::redis-sentinel": 11000,
"8975:::mysqld": 3306
}


## mysql

GRANT SELECT, PROCESS, SHOW DATABASES, SUPER, REPLICATION CLIENT ON *.* TO 'zbxmonitor'@'%' identified by PASSWORD'*FCF2447F7AC0D5C6E35EE3D64452E579A1D802C0';

e7yungtztj7rcEaecMe

## mongo

监控角色

use admin
db.createUser(
{
user: "zbxmonitor",
pwd: "e7yungtztj7rcEaecMe",
roles: [ { role: "readAnyDatabase", db: "admin" }, { "role" : "clusterMonitor", "db" : "admin" }]
}
)

## rabbitMQ

./sbin/rabbitmqctl add_user n9e_monitor vkwticsjya9KFhoewit1xdFFslbJjoaz;
./sbin/rabbitmqctl set_user_tags n9e_monitor administrator;



## elasticSearch

curl -u elastic:lhzq@123qwe -X POST "localhost:9200/_security/user/zbxmonitor" -H "Content-Type: application/json" -d'
{
"password" : "e7yungtztj7rcEaecMe",
"roles" : ["monitoring_role"],
"full_name" : "Monitoring User",
"email" : "monitoring_user@example.com"
}'


curl -u elastic:lhzq@123qwe  -X POST "localhost:9200/_security/role/monitoring_role" -H "Content-Type: application/json" -d'
{
"cluster": ["monitor"],
"indices": [
{
"names": ["*"],
"privileges": ["read"]
}
]
}'

## redis


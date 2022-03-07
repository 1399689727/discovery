





conf      force

netstat
ip
env

n9e_url
n9e_token
db_branch_mapping



server.Template = map[string]int{

"cdc": 2043, "dm-master": 2043, "dm-worker": 2043, "pd-server": 2043, 
"tidb-server": 2043, "tikv-server": 2043,

    "codis-dashboard": 2040, "codis-fe": 2040, "codis-proxy": 2040, "codis-server": 2040,
    "redis-server": 2039, "redis-sentinel": 2039,
    "mongod": 2041,
    "canal": 2223,
    "zookeeper": 2322,
}


cdc:::2043|||dm-master:::2043|||dm-worker:::2043|||pd-server:::2043|||tidb-server:::2043|||tikv-server:2043|||codis-dashboard:::2040|||codis-fe:::2040|||
codis-proxy:::2040|||codis-server:::2040|||redis-server:::2039|||redis-sentinel:::2039|||mongod:::2041|||canal:::2223|||zookeeper:::2322|||

package main

import (
	"fmt"
	"os"
	"text/template"
)

type MiddleWare struct {
	Host     	 string
	Port     	 int
	Cluster  string
	BusinessUnit string
}

// 定义数据库配置结构体
type MySQL struct {
	Host     	 string
	Port     	 int
	Username 	 string
	Password 	 string
	Cluster  string
	BusinessUnit string
}

// 定义Redis配置结构体
type Redis struct {
	Host     	 string
	Port     	 int
	Password 	 string
	Cluster  string
	BusinessUnit string
}

type Codis struct {
	Host     	 string
	Port     	 int
	Password 	 string
	Cluster  string
	BusinessUnit string
}

type RedisSentinel struct {
	Host    	 string
	Port     	 int
	Cluster  string
	BusinessUnit string
}

// 定义MongoDB配置结构体
type Mongo struct {
	Host     string
	Port     int
	Username string
	Password string
	Cluster  string
	BusinessUnit string
}

type RabbitMQ struct {
	Host     string
	Port     int
	Username string
	Password string
	Cluster  string
	BusinessUnit string
}

type Zookeeper struct {
	Host     string
	Port     int
	Cluster  string
	BusinessUnit string
}

// 定义Telegraf配置结构体
type TelegrafConfig struct {
	MiddleWares     []MiddleWare
	MySQLs   	    []MySQL
	Redises	    	[]Redis
	Codises         []Codis
	RedisSentinels  []RedisSentinel
	Mongos 		    []Mongo
	RabbitMQs       []RabbitMQ
	Zookeepers      []Zookeeper
}

func main() {


	tmpl := `# Telegraf Configuration

[global_tags]
[agent]
  interval = "30s"
  round_interval = true
  metric_batch_size = 1000
  metric_buffer_limit = 10000
  collection_jitter = "0s"
  flush_interval = "10s"
  flush_jitter = "0s"
  precision = "0s"
  hostname = ""
  omit_hostname = false
[[outputs.file]]
  files = ["stdout"]


# 输入插件 - MiddleWares
{{ range $index, $db := .MiddleWares }}
[[inputs.net_response]]
  protocol = "tcp"
  address = "{{ $db.Host }}:{{ $db.Port }}"
  [inputs.net_response.tags]
    db_category = "mysql"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - MySQL
# servers = ["zbxmonitor:e7yungtztj7rcEaecMe@tcp(127.0.0.1:3308)/?tls=false"]
{{ range $index, $db := .MySQLs }}
[[inputs.mysql]]
  servers = ["{{ $db.Username }}:{{ $db.Password }}@tcp({{ $db.Host }}:{{ $db.Port }})/?tls=false"]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_category = "mysql"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Redis
# servers = ["tcp://:RXfvuz4Cwfsad1223@172.30.75.21:6379"]
{{ range $index, $db := .Redises }}
[[inputs.redis]]
  servers = ["tcp://:{{ $db.Password }}@{{ $db.Host }}:{{ $db.Port }}"]
  [inputs.redis.tags]
    db_category = "redis_server"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Redis Sentinel
# servers = ["tcp://127.0.0.1:26379"]
{{ range $index, $db := .RedisSentinels }}
[[inputs.redis_sentinel]]
servers = ["tcp://{{ $db.Host }}:{{ $db.Port }}"]
  [inputs.redis_sentinel.tags]
    db_category = "redis_sentinel"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Codis
# servers = ["tcp://:VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz@172.30.75.21:6383"]
{{ range $index, $db := .Redises }}
[[inputs.redis]]
  servers = ["tcp://:{{ $db.Password }}@{{ $db.Host }}:{{ $db.Port }}"]
  [inputs.redis.tags]
    db_category = "codis_server"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - MongoDB
#  servers = ["mongodb://zbxmonitor:e7yungtztj7rcEaecMe@127.0.0.1:27018/?connect=direct"]
{{ range $index, $db := .Mongos }}
[[inputs.mongodb]]
  servers = ["mongodb://{{ $db.Username }}:{{ $db.Password }}@{{ $db.Host }}:{{ $db.Port }}/?connect=direct"]
  [inputs.mongodb.tags]
    db_category = "mongodb"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - RabbitMQ
# url = "http://172.30.75.21:15672"
{{ range $index, $db := .RabbitMQs }}
[[inputs.rabbitmq]]
  url = "http://{{ $db.Host }}:{{ $db.Port }}"
  username = "{{ $db.Username }}"
  password = "{{ $db.Password }}"
  [inputs.rabbitmq.tags]
    db_category = "rabbitmq.node"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Zookeeper
# servers = ["172.30.75.21:2181"]
{{ range $index, $db := .Zookeepers }}
[[inputs.zookeeper]]
  servers = [ "{{ $db.Host}}:{{ $db.Port }}" ]
  [inputs.zookeeper.tags]
    db_category = "zookeeper"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"

{{ end }}

`

	telegrafConfig := TelegrafConfig{
		MiddleWares: []MiddleWare{
			{
				Host:          "127.0.0.1",
				Port:          3308,
				Cluster:   "test_mysql01",
				BusinessUnit:  "test",
			},
			{
				Host:          "127.0.0.1",
				Port:          3310,
				Cluster:   "test_mysql02",
				BusinessUnit:  "test",
			},
			{	// ip
				Host:          "172.30.75.21",
				Port:          6379,
				Cluster:   "test_redis",
				BusinessUnit:  "test",
			},
			{	// ip
				Host:          "172.30.75.21",
				Port:           26379,
				Cluster:   "test_redis_sentinel",
				BusinessUnit:  "test",
			},
			{
				Host:          "172.30.75.21",
				Port:          6383,
				Cluster:   "test_codis",
				BusinessUnit:  "test",
			},
			{
				Host:          "172.30.75.21",
				Port:          27018,
				Cluster:   "test_mongo",
				BusinessUnit:  "test",
			},
			{
				Host:          "172.30.75.21",
				Port:          15672,
				Cluster:   "test_mongo",
				BusinessUnit:  "test",
			},
			{
				Host:          "172.30.75.21",
				Port:          2181,
				Cluster:   "test_zk",
				BusinessUnit:  "test",
			},
		},
		MySQLs: []MySQL{
			{
				Host:          "127.0.0.1",
				Port:          3308,
				Username:      "zbxmonitor",
				Password:      "e7yungtztj7rcEaecMe",
				Cluster:   "test_mysql01",
				BusinessUnit:  "test",
			},
			{
				Host:          "127.0.0.1",
				Port:          3310,
				Username:      "zbxmonitor",
				Password:      "e7yungtztj7rcEaecMe",
				Cluster:       "test_mysql02",
				BusinessUnit:  "test",
			},
		},
		Redises: []Redis{
			{	// ip 
				Host:          "172.30.75.21",
				Port:          6379,
				Password:      "RXfvuz4Cwfsad1223",
				Cluster:       "test_redis",
				BusinessUnit:  "test",
			},
		},
		RedisSentinels: []RedisSentinel{
			{	// ip
				Host:          "172.30.75.21",
				Port:           26379,
				Cluster:       "test_redis_sentinel",
				BusinessUnit:  "test",
			},
		},
		Codises: []Codis{
			{
				Host:          "172.30.75.21",
				Port:          6383,
				Password:      "VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz",
				Cluster:   "test_codis",
				BusinessUnit:  "test",
			},
		},
		Mongos: []Mongo{
			{
				Host:          "172.30.75.21",
				Port:          27018,
				Username:      "zbxmonitor",
				Password:      "e7yungtztj7rcEaecMe",
				Cluster:   "test_mongo",
				BusinessUnit:  "test",
			},
		},
		RabbitMQs: []RabbitMQ{
			{
				Host:          "172.30.75.21",
				Port:          15672,
				Username:      "n9e_monitor",
				Password:      "vkwticsjya9KFhoewit1xdFFslbJjoaz",
				Cluster:   "test_mongo",
				BusinessUnit:  "test",
			},
		},
		Zookeepers: []Zookeeper{
			{
				Host:          "172.30.75.21",
				Port:          2181,
				Cluster:   "test_zk",
				BusinessUnit:  "test",
			},
		},
	}
	// 创建模板
	t, err := template.New("telegrafConfig").Funcs(template.FuncMap{
		"join": func(elements []string, sep string) string {
		return fmt.Sprintf("%s", sep, elements)
	},
	}).Parse(tmpl)
		if err != nil {
		fmt.Println("模板解析失败:", err)
		return
	}

		// 生成Telegraf配置文件
		err = t.Execute(os.Stdout, telegrafConfig)
		if err != nil {
		fmt.Println("生成配置文件失败:", err)
		return
	}

}

// /data0/service/telegraf/telegraf-1.26.1/usr/bin/telegraf  -config /data0/service/telegraf/telegraf-1.26.1/etc/telegraf/telegraf.d/1.conf
// /data0/service/telegraf/telegraf-1.26.1/usr/bin/telegraf  -config /data0/service/telegraf/telegraf-1.26.1/etc/telegraf/telegraf.d/net_response.conf

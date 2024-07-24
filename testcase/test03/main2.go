package main

import (
	"fmt"
	"os"
	"text/template"
)

// 定义数据库配置结构体
type Database struct {
	Host     string
	Port     int
	Username string
	Password string
	DBName   string
}

// 定义Redis配置结构体
type Redis struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type RedisSentinel struct {
	Host     string
	Port     int
}

// 定义MongoDB配置结构体
type Mongo struct {
	Host     string
	Port     int
	Username string
	Password string
	DB       string
}

// 定义Kafka配置结构体
type Kafka struct {
	Brokers []string
	Topic   string
}

// 定义RabbitMQ配置结构体
type RabbitMQ struct {
	Host     string
	Port     int
	Username string
	Password string
	Queue    string
}

// 定义Zookeeper配置结构体
type Zookeeper struct {
	Host string
	Port int
}

// 定义Nacos配置结构体
type Nacos struct {
	Host    string
	Port    int
	Context string
}

// 定义Telegraf配置结构体
type TelegrafConfig struct {
	Databases   []Database
	Redises     []Redis
	Mongos      []Mongo
	Kafkas      []Kafka
	RabbitMQs   []RabbitMQ
	Zookeepers  []Zookeeper
	NacosServer Nacos
}

func main() {
	// 定义Telegraf配置文件模板
	tmpl := `# Telegraf Configuration

# 输入插件 - MySQL
[[inputs.mysql]]
  {{ range $index, $db := .Databases }}
  [[inputs.mysql.servers]]
    address = "{{ $db.Host }}:{{ $db.Port }}"
    username = "{{ $db.Username }}"
    password = "{{ $db.Password }}"
    db_name = "{{ $db.DBName }}"
  {{ end }}
  
# 输入插件 - Redis
[[inputs.redis]]
  {{ range $index, $redis := .Redises }}
  servers = ["{{ $redis.Host }}:{{ $redis.Port }}"]
  password = "{{ $redis.Password }}"
  db = {{ $redis.DB }}
  {{ end }}

# 输入插件 - MongoDB
[[inputs.mongodb]]
  {{ range $index, $mongo := .Mongos }}
  servers = [ "{{ $mongo.Host }}:{{ $mongo.Port }}" ]
  username = "{{ $mongo.Username }}"
  password = "{{ $mongo.Password }}"
  gather_perdb_stats = true
  gather_topmetrics = false
  db_override = "{{ $mongo.DB }}"
  {{ end }}
  
# 输入插件 - Kafka
[[inputs.kafka_consumer]]
  {{ range $index, $kafka := .Kafkas }}
  brokers = [ "{{ join $kafka.Brokers "\", \"" }}" ]
  topics = [ "{{ $kafka.Topic }}" ]
  consumer_group = "telegraf"
  {{ end }}
  
# 输入插件 - RabbitMQ
[[inputs.rabbitmq]]
  {{ range $index, $rabbitmq := .RabbitMQs }}
  url = "http://{{ $rabbitmq.Host }}:{{ $rabbitmq.Port }}"
  username = "{{ $rabbitmq.Username }}"
  password = "{{ $rabbitmq.Password }}"
  queues = [ "{{ $rabbitmq.Queue }}" ]
  {{ end }}
  
# 输入插件 - Zookeeper
[[inputs.zookeeper]]
  {{ range $index, $zookeeper := .Zookeepers }}
  servers = [ "{{ $zookeeper.Host
  }}:{{ $zookeeper.Port }}" ]
  {{ end }}

# 输入插件 - Nacos (??)

[[inputs.nacos]]
  servers = ["{{ .NacosServer.Host }}:{{ .NacosServer.Port }}"]
  context = "{{ .NacosServer.Context }}"

# 输出插件 - InfluxDB(??)

[[outputs.influxdb]]
  urls = ["http://localhost:8086"]
  database = "telegraf"
  username = "telegraf"
  password = "telegraf"
`

	// 创建Telegraf配置结构体实例
	telegrafConfig := TelegrafConfig{
		Databases: []Database{
			{
				Host:     "localhost",
				Port:     3306,
				Username: "user1",
				Password: "password1",
				DBName:   "db1",
			},
			{
				Host:     "localhost",
				Port:     3307,
				Username: "user2",
				Password: "password2",
				DBName:   "db2",
			},
		},
		Redises: []Redis{
			{
				Host:     "localhost",
				Port:     6379,
				Password: "redispassword",
				DB:       0,
			},
			{
				Host:     "localhost",
				Port:     6380,
				Password: "redispassword",
				DB:       1,
			},
		},
		Mongos: []Mongo{
			{
				Host:     "localhost",
				Port:     27017,
				Username: "mongo1",
				Password: "mongopassword1",
				DB:       "db1",
			},
			{
				Host:     "localhost",
				Port:     27018,
				Username: "mongo2",
				Password: "mongopassword2",
				DB:       "db2",
			},
		},
		Kafkas: []Kafka{
			{
				Brokers: []string{
					"localhost:9092",
					"localhost:9093",
				},
				Topic: "telegraf",
			},
		},
		RabbitMQs: []RabbitMQ{
			{
				Host:     "localhost",
				Port:     15672,
				Username: "guest",
				Password: "guest",
				Queue:    "telegraf",
			},
		},
		Zookeepers: []Zookeeper{
			{
				Host: "localhost",
				Port: 2181,
			},
		},
		NacosServer: Nacos{
			Host:    "localhost",
			Port:    8848,
			Context: "telegraf",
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
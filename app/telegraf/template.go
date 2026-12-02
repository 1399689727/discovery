package telegraf

import (
	"discovery/pkg/logger"
	"discovery/pkg/setting"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

func (pro *Telegraf) GenTemplate() (err error) {

	if err = pro.genTemplate(); err != nil {
		return
	}
	// 创建模板
	t, err := template.New("telegrafConfig").Funcs(template.FuncMap{
		"join": func(elements []string, sep string) string {
			return fmt.Sprintf("%s", sep, elements)
		},
	}).Parse(pro.Templ)
	if err != nil {
		fmt.Println("parse config file error:", err)
		return
	}

	telegrafConfig := pro.TelegrafConfig
	// 如果目录不存在就创建目录
	dirname := filepath.Dir(setting.ProSetting.PromeTelegrafConf)
	if _, err := os.Stat(dirname); os.IsNotExist(err) {
		err := os.MkdirAll(dirname, os.ModePerm)
		if err != nil {
			logger.Error(err.Error())
			return errors.New("Directory created failed")
		} else {
			fmt.Println("Directory created successfully")
		}
	}
	// 创建配置文件
	file, err := os.OpenFile(setting.ProSetting.PromeTelegrafConf, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {

		return
	}
	logger.Info("generate telegraf:", setting.ProSetting.PromeTelegrafConf)
	// 生成Telegraf配置文件
	err = t.Execute(file, telegrafConfig)
	if err != nil {
		logger.Error("telegrafConfig:", err)
		return errors.New("generate telegrafConfig failed")
	}
	return pro.restartTelegraf()
}

func (pro *Telegraf) genTemplate() (err error) {

	tmpl := `# Telegraf Configuration

# 输入插件 - MiddleWares
{{ range $index, $db := .MiddleWares }}
[[inputs.net_response]]
  protocol = "tcp"
  address = "{{ $db.Host }}:{{ $db.Port }}"
  [inputs.net_response.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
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
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Redis
# servers = ["tcp://:RXfvuz4Cwfsad1223@172.30.75.21:6379"]
{{ range $index, $db := .Redises }}
[[inputs.redis]]
  servers = ["tcp://:{{ $db.Password }}@{{ $db.Host }}:{{ $db.Port }}"]
  [inputs.redis.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Redis Sentinel
# servers = ["tcp://127.0.0.1:26379"]
{{ range $index, $db := .RedisSentinels }}
[[inputs.redis_sentinel]]
servers = ["tcp://{{ $db.Host }}:{{ $db.Port }}"]
  [inputs.redis_sentinel.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - CodisServer
# servers = ["tcp://:VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz@172.30.75.21:6383"]
{{ range $index, $db := .CodisServeres }}
[[inputs.redis]]
  servers = ["tcp://:{{ $db.Password }}@{{ $db.Host }}:{{ $db.Port }}"]
  [inputs.redis.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - MongoDB
#  servers = ["mongodb://zbxmonitor:e7yungtztj7rcEaecMe@127.0.0.1:27018/?connect=direct"]
{{ range $index, $db := .Mongos }}
[[inputs.mongodb]]
  servers = ["mongodb://{{ $db.Username }}:{{ $db.Password }}@{{ $db.Host }}:{{ $db.Port }}/?connect=direct"]
  [inputs.mongodb.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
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
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - KafkaEs
#  http://10.68.37.168:3002/metrics
{{ range $index, $db := .KafkaEs }}
[[inputs.prometheus]]
  urls = [ "http://{{ $db.Host}}:{{ $db.Port }}/metrics" ]
  [inputs.prometheus.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Zookeeper
# servers = ["172.30.75.21:2181"]
{{ range $index, $db := .Zookeepers }}
[[inputs.zookeeper]]
  servers = [ "{{ $db.Host}}:{{ $db.Port }}" ]
  [inputs.zookeeper.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Nacos
# urls = ["http://172.30.75.37:8848/actuator/prometheus"]
{{ range $index, $db := .Nacoses }}
[[inputs.prometheus]]
  urls = [ "http://{{ $db.Host}}:{{ $db.Port }}/actuator/prometheus" ]
  [inputs.prometheus.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - etcd
# curl http://172.30.65.37:2379/metrics
{{ range $index, $db := .Etcds }}
[[inputs.prometheus]]
  urls = [ "http://{{ $db.Host}}:{{ $db.Port }}/metrics" ]
  [inputs.prometheus.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Canal
# http://10.68.36.119:11112/metrics"
{{ range $index, $db := .Canals }}
[[inputs.prometheus]]
  urls = [ "http://{{ $db.Host}}:{{ $db.Port }}/metrics" ]
  [inputs.prometheus.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - ES
# curl -u elastic:uimjNYMFZwjSVGqJjZAo http://172.30.64.46:9200/_cat/nodes
# servers = ["http://elastic:uimjNYMFZwjSVGqJjZAo@172.30.64.44:9200"]
{{ range $index, $db := .Elastics }}
[[inputs.elasticsearch]]
  servers = ["http://{{ $db.Username }}:{{ $db.Password }}@{{ $db.Host}}:{{ $db.Port }}"]
  [inputs.elasticsearch.tags]
    db_important = "{{ $db.Important }}"
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

`
	pro.Templ = tmpl
	return
}

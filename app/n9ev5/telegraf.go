package n9ev5

import (
	"discovery/env"
	"discovery/pkg/setting"
	"fmt"
	"github.com/sirupsen/logrus"
	"os"
	"os/exec"
	"strings"
	"text/template"
)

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

type N9eV5 struct {
	Config 					 *env.N9eConfig
	Templ 					 string
	PidServicePortMap        map[string][]int
	TelegrafConfig
}

func (v5 *N9eV5)getMonitorPort() (err error) {

	MiddleWares  :=  []MiddleWare{}
	//MiddleWareMap := make(map[MiddleWare]string)
	newPidServicePort := make(map[string]int)

	for pid_service, ports := range v5.PidServicePortMap {
		logrus.Info(pid_service)
		service := strings.Split(pid_service, ":::")[1]
		switch service {
		case "mysqld":
			newPidServicePort[pid_service] = ports[0]
		case "redis-server":
			newPidServicePort[pid_service] = ports[0]
		case "mongod":
			newPidServicePort[pid_service] = ports[0]
		case "beam.smp":
			for _, p := range ports {
				if (p >= 15672 && p < 15692) {
					newPidServicePort[pid_service] = p
				}
			}
		case "canal":
			newPidServicePort[pid_service] = ports[len(ports)-1]
		case "kafka":
			for _, p := range ports {
				if (p >= 9092 && p < 9999) || (p >= 19092 && p < 19999) {
					newPidServicePort[pid_service] = p
				}
			}
		case "zookeeper":
			for _, p := range ports {
				if (p >= 2181 && p < 2189) {
					newPidServicePort[pid_service] = p
				}
			}
		default:
			newPidServicePort[pid_service] = ports[0]
		}
	}

	for pid_service, port := range newPidServicePort {
		m := MiddleWare{}
		service := strings.Split(pid_service, ":::")[1]
		switch service {
		case "mysqld":
			m.Host =  "127.0.0.1"
		default:
			m.Host =  setting.AppSetting.IP
		}
		m.Port = port
		m.DBCategory = service
		m.BusinessUnit = "test"
		m.Cluster = "test"
		//MiddleWareMap[m] = service
		MiddleWares = append(MiddleWares, m)
	}

	//v5.MiddleWareMap = MiddleWareMap
	v5.MiddleWares = MiddleWares
	logrus.Info("MiddleWares:", MiddleWares)
	return
}

func (v5 *N9eV5)GetServices() (err error) {


	mys := []MySQL{}
	rdses := []Redis{}
	cods := []Codis{}
	rds_sentinels := []RedisSentinel{}
	mgos := []Mongo{}
	zoos := []Zookeeper{}
	mqs := []RabbitMQ{}

	for _, middleware := range v5.MiddleWares {
		logrus.Debug(middleware.DBCategory)
		switch middleware.DBCategory {
		case "mysqld":
			my := &MySQL{}
			my.MiddleWare = middleware
			err = my.Test()
			if err != nil {
				return err
			}
			mys = append(mys, *my)
		case "redis-server":
			rds := &Redis{}
			rds.MiddleWare = middleware
			err = rds.Test()
			if err != nil {
				return err
			}
			rdses = append(rdses, *rds)
		case "codis-server":
			rds := &Codis{}
			rds.MiddleWare = middleware
			err = rds.Test()
			if err != nil {
				return err
			}
			cods = append(cods, *rds)
		case "redis-sentinel":
			sentinel := &RedisSentinel{}
			sentinel.MiddleWare = middleware
			rds_sentinels = append(rds_sentinels, *sentinel)
		case "mongod":
			mgo := &Mongo{}
			mgo.MiddleWare = middleware
			err = mgo.Test()
			if err != nil {
				return err
			}
			mgos = append(mgos, *mgo)
		case "zookeeper":
			zoo := &Zookeeper{}
			zoo.MiddleWare = middleware
			err = zoo.Test()
			if err != nil {
				return err
			}
			zoos = append(zoos, *zoo)
		case "beam.smp":
			mq := &RabbitMQ{}
			mq.MiddleWare = middleware
			err = mq.Test()
			if err != nil {
				return err
			}
			mqs = append(mqs, *mq)
		}
	}

	v5.MySQLs = mys
	v5.Redises = rdses
	v5.Codises = cods
	v5.RedisSentinels = rds_sentinels
	v5.Mongos = mgos
	v5.Zookeepers = zoos
	v5.RabbitMQs = mqs
	return nil
}

func (v5 *N9eV5)getTemplate() (err error) {


	tmpl := `# Telegraf Configuration

# 输入插件 - MiddleWares
{{ range $index, $db := .MiddleWares }}
[[inputs.net_response]]
  protocol = "tcp"
  address = "{{ $db.Host }}:{{ $db.Port }}"
  [inputs.net_response.tags]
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
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"
{{ end }}

# 输入插件 - Codis
# servers = ["tcp://:VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz@172.30.75.21:6383"]
{{ range $index, $db := .Codises }}
[[inputs.redis]]
  servers = ["tcp://:{{ $db.Password }}@{{ $db.Host }}:{{ $db.Port }}"]
  [inputs.redis.tags]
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
    db_category = "{{ $db.DBCategory }}"
    db_cluster = "{{ $db.Cluster }}"
    db_business_unit = "{{ $db.BusinessUnit }}"

{{ end }}
`
	v5.Templ = tmpl
	return
}

func (v5 *N9eV5)Delete() (err error) {

	// os.Stat 函数用于获取文件的信息
	_, err = os.Stat(setting.AppSetting.TelegrafConf)
	if err != nil {
		err = os.Remove(setting.AppSetting.TelegrafConf)
		logrus.Error(err.Error())
		// toDo：alert notification
		return err
	}
	return nil
}

func (v5 *N9eV5)Update() (err error) {

	fmt.Println("ports..")
	if err = v5.getMonitorPort(); err != nil {
		return
	}
	fmt.Println("service..")
	if err = v5.GetServices(); err != nil {
		return
	}
	if err = v5.getTemplate(); err != nil {
		return
	}

	logrus.Info("template...")
	// 创建模板
	t, err := template.New("telegrafConfig").Funcs(template.FuncMap{
		"join": func(elements []string, sep string) string {
			return fmt.Sprintf("%s", sep, elements)
		},
	}).Parse(v5.Templ)
	if err != nil {
		fmt.Println("parse config file error:", err)
		return err
	}
	logrus.Info("telegraf...")
	telegrafConfig := v5.TelegrafConfig
	// 创建配置文件
	file, err := os.OpenFile(setting.AppSetting.TelegrafConf, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	// 生成Telegraf配置文件
	err = t.Execute(file, telegrafConfig)
	if err != nil {
		fmt.Println("generate config file error:", err)
		return err
	}
	// restart telegraf
	cmd := exec.Command("bash", "-c", "systemctl restart telegraf")
	output, err := cmd.Output()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	logrus.Info("restart telegraf:", string(output))

	// status telegraf
	cmd = exec.Command("bash", "-c", "systemctl status telegraf")
	output, err = cmd.Output()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	logrus.Info("status telegraf:", string(output))
	return nil
}

func (v5 *N9eV5)Entrance() (err error) {

	// toDo: 改成 query / delete / update / delete & update
	if v5.Config.CmdType == "query" {
		return nil
	} else if  v5.Config.CmdType == "delete" {
		return v5.Delete()
	} else if  v5.Config.CmdType == "update" {
		return v5.Update()
	} else if  v5.Config.CmdType == "update_force" {
		err := v5.Delete()
		if err != nil {
			// toDo: alert notification
			return err
		}
		err = v5.Update()
		if err != nil {
			// toDo: alert notification
			return err
		}

	} else {
		// toDo: not support
		return nil
	}

	//else if  v5.Config.CmdType == "delete" || v5.Config.CmdType == "update_force" {
	//
	//	// os.Stat 函数用于获取文件的信息
	//	_, err = os.Stat(setting.AppSetting.TelegrafConf)
	//	if err != nil {
	//		err = os.Remove(setting.AppSetting.TelegrafConf)
	//		logrus.Error(err.Error())
	//		// toDo：alert notification
	//		return err
	//	}
	//
	//	cmd := exec.Command("bash", "-c", "systemctl restart telegraf")
	//	output, err := cmd.Output()
	//	if err != nil {
	//		logrus.Error(err.Error())
	//		// toDo：alert notification
	//		return err
	//	}
	//	logrus.Info("restart telegraf:", string(output))
	//
	//}

	//if v5.Config.CmdType == "update" || v5.Config.CmdType == "update_force" {
	//
	//	fmt.Println("ports..")
	//	if err = v5.getPorts(); err != nil {
	//		return
	//	}
	//	fmt.Println("service..")
	//	if err = v5.GetSerivces(); err != nil {
	//		return
	//	}
	//	if err = v5.getTemplate(); err != nil {
	//		return
	//	}
	//
	//	logrus.Info("template...")
	//	// 创建模板
	//	t, err := template.New("telegrafConfig").Funcs(template.FuncMap{
	//		"join": func(elements []string, sep string) string {
	//			return fmt.Sprintf("%s", sep, elements)
	//		},
	//	}).Parse(v5.Templ)
	//	if err != nil {
	//		fmt.Println("parse config file error:", err)
	//		return err
	//	}
	//	logrus.Info("telegraf...")
	//	telegrafConfig := v5.TelegrafConfig
	//	// 创建配置文件
	//	file, err := os.OpenFile(setting.AppSetting.TelegrafConf, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	//	if err != nil {
	//		logrus.Error(err.Error())
	//		return err
	//	}
	//
	//	// 生成Telegraf配置文件
	//	err = t.Execute(file, telegrafConfig)
	//	if err != nil {
	//		fmt.Println("generate config file error:", err)
	//		return err
	//	}
	//	// restart telegraf
	//	cmd := exec.Command("bash", "-c", "systemctl restart telegraf")
	//	output, err := cmd.Output()
	//	if err != nil {
	//		logrus.Error(err.Error())
	//		return err
	//	}
	//	logrus.Info("restart telegraf:", string(output))
	//
	//	// status telegraf
	//	cmd = exec.Command("bash", "-c", "systemctl status telegraf")
	//	output, err = cmd.Output()
	//	if err != nil {
	//		logrus.Error(err.Error())
	//		return err
	//	}
	//	logrus.Info("status telegraf:", string(output))
	//}
	return nil
}


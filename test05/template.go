package test05




//func main() {
//
//
//	telegrafConfig := TelegrafConfig{
//		MiddleWares: []MiddleWare{
//			{
//				Host:          "127.0.0.1",
//				Port:          3308,
//				Cluster:   "test_mysql01",
//				BusinessUnit:  "test",
//			},
//			{
//				Host:          "127.0.0.1",
//				Port:          3310,
//				Cluster:   "test_mysql02",
//				BusinessUnit:  "test",
//			},
//			{	// ip
//				Host:          "172.30.75.21",
//				Port:          6379,
//				Cluster:   "test_redis",
//				BusinessUnit:  "test",
//			},
//			{	// ip
//				Host:          "172.30.75.21",
//				Port:           26379,
//				Cluster:   "test_redis_sentinel",
//				BusinessUnit:  "test",
//			},
//			{
//				Host:          "172.30.75.21",
//				Port:          6383,
//				Cluster:   "test_codis",
//				BusinessUnit:  "test",
//			},
//			{
//				Host:          "172.30.75.21",
//				Port:          27018,
//				Cluster:   "test_mongo",
//				BusinessUnit:  "test",
//			},
//			{
//				Host:          "172.30.75.21",
//				Port:          15672,
//				Cluster:   "test_mongo",
//				BusinessUnit:  "test",
//			},
//			{
//				Host:          "172.30.75.21",
//				Port:          2181,
//				Cluster:   "test_zk",
//				BusinessUnit:  "test",
//			},
//		},
//		MySQLs: []MySQL{
//			{
//				MiddleWare: MiddleWare{
//									Host:      "127.0.0.1",
//									Port:         3308,
//									Cluster:      "test_mysql01",
//									BusinessUnit: "test",
//				},
//				Username:      "zbxmonitor",
//				Password:      "e7yungtztj7rcEaecMe",
//
//			},
//			{
//				MiddleWare: MiddleWare{
//									Host:         "127.0.0.1",
//									Port:         3310,
//									Cluster:      "test_mysql02",
//									BusinessUnit: "test",
//				},
//				Username:      "zbxmonitor",
//				Password:      "e7yungtztj7rcEaecMe",
//
//			},
//		},
//		Redises: []Redis{
//
//			{
//				MiddleWare: MiddleWare{
//									Host:          "172.30.75.21",
//									Port:          6379,
//									Cluster:       "test_redis",
//									BusinessUnit:  "test",
//									},
//				Password:      "RXfvuz4Cwfsad1223",
//			},
//		},
//		RedisSentinels: []RedisSentinel{
//			{	// ip
//				MiddleWare: MiddleWare{
//									Host:         "172.30.75.21",
//									Port:         26379,
//									Cluster:      "test_redis_sentinel",
//									BusinessUnit: "test",
//								},
//			},
//		},
//		Codises: []Codis{
//			{Redis: Redis{
//				MiddleWare: MiddleWare{
//								Host:         "172.30.75.21",
//								Port:         6383,
//								Cluster:      "test_codis",
//								BusinessUnit: "test",
//								},
//				Password:     "VobkqaJlVmtz08ami1faxYuhrmodguhYmpzmnGiz",
//
//			},
//			},
//		},
//		Mongos: []Mongo{
//			{
//				MiddleWare: MiddleWare{
//								Host:          "172.30.75.21",
//								Port:          27018,
//								Cluster:       "test_mongo",
//								BusinessUnit:  "test",
//				},
//				Username:      "zbxmonitor",
//				Password:      "e7yungtztj7rcEaecMe",
//			},
//		},
//		RabbitMQs: []RabbitMQ{
//			{
//				MiddleWare: MiddleWare{
//								Host:          "172.30.75.21",
//								Port:          15672,
//								Cluster:       "test_mongo",
//								BusinessUnit:  "test",
//							},
//				Username:      "n9e_monitor",
//				Password:      "vkwticsjya9KFhoewit1xdFFslbJjoaz",
//			},
//		},
//		Zookeepers: []Zookeeper{
//			{
//				MiddleWare: MiddleWare{
//								Host:         "172.30.75.21",
//								Port:         2181,
//								Cluster:      "test_zk",
//								BusinessUnit: "test",
//				},
//			},
//		},
//	}
//	// 创建模板
//	t, err := template.New("telegrafConfig").Funcs(template.FuncMap{
//		"join": func(elements []string, sep string) string {
//			return fmt.Sprintf("%s", sep, elements)
//		},
//	}).Parse(tmpl)
//	if err != nil {
//		fmt.Println("parse config file error:", err)
//		return
//	}
//
//	// 生成Telegraf配置文件
//	err = t.Execute(os.Stdout, telegrafConfig)
//	if err != nil {
//		fmt.Println("generate config file error:", err)
//		return
//	}
//
//}

// /data0/service/telegraf/telegraf-1.26.1/usr/bin/telegraf  -config /data0/service/telegraf/telegraf-1.26.1/etc/telegraf/telegraf.d/1.conf
// /data0/service/telegraf/telegraf-1.26.1/usr/bin/telegraf  -config /data0/service/telegraf/telegraf-1.26.1/etc/telegraf/telegraf.d/net_response.conf

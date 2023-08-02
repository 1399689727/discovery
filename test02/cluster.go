package main
//
//import (
//	"bytes"
//	"database/sql"
//	"fmt"
//	"github.com/Shopify/sarama"
//	"github.com/sirupsen/logrus"
//	"log"
//	"os/exec"
//	"strings"
//)
//
//
//// cdc:2354|dm-master:2354|dm-worker:2354|pd-server:2354|tikv-server:2354
//// mysqld:2352         获取用户名、密码
//// tidb-server:2354
//// |codis-dashboard:2348|codis-fe:2348|codis-proxy:2348|codis-server:2348 获取
//// |redis-server:2353|redis-sentinel:2353
//// |mongod:2351
//// |canal:2349|otter:2495|
//// zookeeper:23554|nacos:2635
//// |mysqld:2352|haproxy:2350
//// |alertmanager:2543 |prometheus:2543|PrometheusAlert:2543
//// |beam.smp:2633|kafka:263
//
//
//// 包括：业务线、集群、用户名、密码；
//
//type Cluster interface {
//	GetCluster() error
//}



//type ZKNode struct {
//	IP          string
//	Port        int
//}
//
//
//type ZKCluster []ZKNode

//type KafkaBroker struct {
//	BrokerID 	 int32
//	Rack 		 string
//	Addr 		 string
//}
//
//
//type Brokers []KafkaBroker





//type MyNode struct {
//	ServerID     int
//	Host 		 string
//	Port  		 int
//	MasterID     int
//	Role         string
//	SlaveUUID    string
//}
//
//
//type MyNodes []MyNode




//type TidbNODE struct {
//	TYPE    		 string
//	INSTANCE 		 string
//	VERSION  		 string
//}
//
//type TidbNODEs []TidbNODE


//func (ana *Analyze)MiddleWareCluster() (err error) {
//
//	// N9eBranches = cdc:2354|dm-master:2354|dm-worker:2354|pd-server:2354|tidb-server:2354|tikv-server:2354
//	// |codis-dashboard:2348|codis-fe:2348|codis-proxy:2348|codis-server:2348
//	// |redis-server:2353|redis-sentinel:2353
//	// |mongod:2351|canal:2349|otter:2495|zookeeper:2355|kafka:2634
//	// |mysqld:2352|haproxy:2350|alertmanager:2543
//	// |prometheus:2543|PrometheusAlert:2543|beam.smp:2633|nacos:2635
//
//	PidServiceMap := make(map[string]MiddleWare)
//	for pid_service, ports := range ana.PidServicePortMap {
//		fmt.Println(pid_service)
//		service := strings.Split(pid_service, ":::")[1]
//		switch service {
//		case "mysqld":
//			my := &Mysqld{}
//			err = my.GetConn(ports)
//			if err != nil {
//				logrus.Error(err.Error())
//				return
//			}
//			err = my.GetCluster()
//			if err != nil {
//				logrus.Error(err.Error())
//				return
//			}
//			PidServiceMap[pid_service] = my
//		case "tidb-server":
//			ti := &TiDB{}
//			err = ti.GetConn(ports)
//			if err != nil {
//				logrus.Error(err.Error())
//				return
//			}
//			err = ti.GetCluster()
//			if err != nil {
//				logrus.Error(err.Error())
//				return
//			}
//			PidServiceMap[pid_service] = ti
//		case "redis-server":
//			rds := &RedisServer{}
//			err = rds.GetConn(ports)
//			if err != nil {
//				logrus.Error(err.Error())
//				return
//			}
//			PidServiceMap[pid_service] = rds
//		case "zookeeper":
//			zoo := &ZooKeeper{}
//			zoo.PidService = pid_service
//			err = zoo.GetConn(ports)
//			if err != nil {
//				logrus.Error(err.Error())
//				return
//			}
//			err = zoo.GetCluster()
//			if err != nil {
//				logrus.Error(err.Error())
//				return
//			}
//		}
//	}
//	ana.PidServiceMap = PidServiceMap
//	return nil
//}
//
//func (ti *TiDB)GetCluster() error {
//
//	cluster :=TidbNODEs{}
//	MyConnStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", ti.User, ti.Pwd, ti.IP, ti.MonitorPort, "information_schema")
//	db, err := sql.Open("mysql", MyConnStr)
//	if err != nil {
//		logrus.Error(err.Error())
//		return err
//	}
//	defer db.Close()
//	fmt.Println("MyConnStr:", MyConnStr)
//	err = db.Ping()
//	if err != nil {
//		logrus.Error(err.Error())
//		return err
//	}
//	sql := fmt.Sprintf("select type, instance, version from INFORMATION_SCHEMA.cluster_info;")
//	//fmt.Println(sql)
//
//	rows, err := db.Query(sql)
//	if err != nil {
//		logrus.Error(err.Error())
//		return err
//	}
//
//	for rows.Next() {
//
//		s := TidbNODE{}
//		if err := rows.Scan(&s.TYPE, &s.INSTANCE, &s.VERSION); err != nil {
//			log.Fatal(err)
//			return err
//		}
//		cluster = append(cluster, s)
//		fmt.Println(fmt.Sprintf("TYPE %s INSTANCE %s VERSION %s", s.TYPE, s.INSTANCE, s.VERSION))
//	}
//	ti.TidbNODEs = cluster
//	return nil
//}
//
//func (my *Mysqld)GetCluster() error {
//
//	cluster := MyNodes{}
//	MyConnStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", my.User, my.Pwd, my.IP, my.MonitorPort, "information_schema")
//	db, err := sql.Open("mysql", MyConnStr)
//	if err != nil {
//		logrus.Error(err.Error())
//		return err
//	}
//	defer db.Close()
//
//	err = db.Ping()
//	if err != nil {
//		logrus.Error(err.Error())
//		return err
//	}
//	sql := fmt.Sprintf("show slave hosts")
//	//fmt.Println(sql)
//
//	rows, err := db.Query(sql)
//	if err != nil {
//		logrus.Error(err.Error())
//		return err
//	}
//	master := MyNode{}
//	master.Host = my.IP
//	master.Port = my.MonitorPort
//	master.Role = "master"
//
//	for rows.Next() {
//		s := MyNode{}
//		if err := rows.Scan(&s.ServerID, &s.Host, &s.Port, &s.MasterID, &s.SlaveUUID); err != nil {
//			log.Fatal(err)
//			return err
//		}
//		s.Role = "slave"
//		master.MasterID = s.MasterID
//		//fmt.Println(s)
//		fmt.Println(fmt.Sprintf("ServerID %d Host %s Port %d MasterID %d SlaveUUID %s", s.ServerID, s.Host, s.Port, s.MasterID, s.SlaveUUID))
//		cluster = append(cluster, s)
//
//	}
//	cluster = append(cluster, master)
//	my.MyNodes = cluster
//	fmt.Println(fmt.Sprintf("ServerID %d Host %s Port %d MasterID %d SlaveUUID %s", master.MasterID, master.Host, master.Port, "", ""))
//	return  nil
//}
//
//func (kafka *Kafka)GetCluster() error {
//
//	var err error
//	server_port := fmt.Sprintf("%s:%s",kafka.IP, kafka.MonitorPort)
//	logrus.Info("server_port:", server_port)
//	ad, err := sarama.NewClusterAdmin(strings.Split(server_port, ","), nil)
//	if err != nil {
//		return err
//	}
//	_brokers, _, err := ad.DescribeCluster()
//	if err != nil {
//		return err
//	}
//	brokers := Brokers{}
//	for _, x := range _brokers {
//		b := KafkaBroker{}
//		b.BrokerID = x.ID()
//		b.Rack = x.Rack()
//		b.Addr = x.Addr()
//		brokers[b.BrokerID] = b
//		fmt.Println(fmt.Sprintf(" BrokerID: %d, Rack %s Addr %s", b.BrokerID, b.Rack, b.Addr))
//	}
//	kafka.Brokers = brokers
//
//
//	return nil
//}
//
//func (zoo *ZooKeeper)GetCluster() (err error) {
//
//	pid := strings.Split(zoo.PidService, ":::")[0]
//	result := fmt.Sprintf("ps -ef|grep -v grep|grep -w %s|awk '{print $NF}'", pid)
//	cmd := exec.Command("bash", "-c", result)
//	var stdout, stderr bytes.Buffer
//	cmd.Stdout = &stdout
//	cmd.Stderr = &stderr
//	err = cmd.Run()
//	config_file, errStr := strings.ReplaceAll(strings.ReplaceAll(string(stdout.Bytes()),"\n", ""), "\"", ""), string(stderr.Bytes())
//	if err != nil {
//		logrus.Error("cmd.Run() failed with %s\n", errStr)
//		return
//	}
//	fmt.Println(config_file)
//
//	_cmd_cluster := fmt.Sprintf("cat %s|grep server.|awk -F \"=\" '{print $2}'|awk -F\":\" '{print $1}'", config_file)
//	cmd_cluster := exec.Command("bash", "-c", _cmd_cluster)
//	//var stdout, stderr bytes.Buffer
//	cmd_cluster.Stdout = &stdout
//	cmd_cluster.Stderr = &stderr
//	err = cmd_cluster.Run()
//	cluster, errStr := strings.Split(string(stdout.Bytes()), "\n"), string(stderr.Bytes())
//	if err != nil {
//		logrus.Error("cmd.Run() failed with %s\n", errStr)
//		return err
//	}
//	fmt.Println(cluster)
//	zk_cluster := ZKCluster{}
//	for _, ip := range cluster {
//		if len(ip) > 0 {
//			node := ZKNode{}
//			node.Port = zoo.MonitorPort
//			node.IP = ip
//			fmt.Println(fmt.Sprintf("ip :%s port: %d", node.IP, node.Port))
//			zk_cluster = append(zk_cluster, node)
//		}
//	}
//	zoo.ZKCluster = zk_cluster
//	return
//
//}

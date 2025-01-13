package prom

import (
	"bytes"
	"context"
	"database/sql"
	"discovery/pkg"
	"discovery/pkg/logger"
	"discovery/pkg/message"
	"discovery/pkg/setting"
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"github.com/samuel/go-zookeeper/zk"
	"github.com/toolkits/pkg/file"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"io/ioutil"
	"net"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"
)


type TelegrafConfig struct {

	MiddleWares     []MiddleWare
	MySQLs   	    []MySQL
	Redises	    	[]RedisServer
	CodisServeres   []CodisServer
	RedisSentinels  []RedisSentinel
	Mongos 		    []Mongo
	RabbitMQs       []RabbitMQ
	KafkaEs			[]KafkaExporter
	Zookeepers      []Zookeeper
	Nacoses         []Nacos
	Etcds           []ETCD
	Canals          []CanalServer
	Elastics        []ElasticSearch
}


type MiddleWare struct {

	Host     	 string
	Port     	 int
	DBCategory   string
	Cluster  	 string
	BusinessUnit string
	Important    string
}

func (mid *MiddleWare)PortTest() error {

	port := strconv.Itoa(mid.Port)
	address := net.JoinHostPort(mid.Host, port)

	// 连接到服务器
	conn, err := net.Dial("tcp", address)
	if err != nil {
		logger.Error(err.Error())
		_ = message.Feishu(fmt.Sprintf("telnet %s %s failed", mid.Host, port))
		return err
	}
	logger.Debug("telnet ", mid.Host, ":", port, " success")
	defer conn.Close()
	return nil
}

type MiddleWareWithPWD struct {
	MiddleWare
	Username 	 string
	Password 	 string
}

type HttpWithNoPwd struct {
	MiddleWare
}

type HttpWithPwd struct {
	MiddleWareWithPWD
}

type MySQL struct {
	MiddleWareWithPWD
}

type RedisServer struct {
	MiddleWareWithPWD
}

type CodisServer struct {
	RedisServer
}

type RedisSentinel struct {
	MiddleWare
}

type Mongo struct {
	MiddleWareWithPWD
}

type RabbitMQ struct {
	HttpWithPwd
}

type KafkaExporter struct {
	HttpWithNoPwd
}

type Zookeeper struct {
	MiddleWare
}

type Nacos struct {
	HttpWithNoPwd
}

type ETCD struct {
	HttpWithNoPwd
}

type CanalServer struct {
	HttpWithNoPwd
}

type ElasticSearch struct {
	HttpWithPwd
}

type MiddleWareTest interface {
	Test() error
}

func (prom *HttpWithNoPwd)TestURL(url string) (err error) {

	// 是否可以通过配置文件
	logger.Debug("prom:", url)
	// 发送GET请求
	client := &http.Client{
		// 20240814 larry fix 发现canal卡住了
		// curl http://10.9.10.126:11115/metrics
		Timeout: 5 * time.Second, // 设置总超时时间为10秒
	}
	resp, err := client.Get(url)
	//resp, err := http.Get(url)
	if err != nil {
		// 20240722 larry fix 服务服务关掉之后的报错
		// Get "http://10.68.36.119:11112/metrics\": dial tcp 10.68.36.119:11112: connect: connection refused
		logger.Error(err.Error())
		_ = message.Feishu(fmt.Sprintf("operation %s failed", url))
		return nil
	}
	defer resp.Body.Close() // 确保在函数结束时关闭响应体

	// 检查HTTP响应状态码
	if resp.StatusCode != http.StatusOK {
		logger.Error(fmt.Printf("status code: %d\n", resp.StatusCode))
		return
	}

	// 读取响应体
	_, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		logger.Error(fmt.Printf("Error reading response body: %s", err))
		return
	}
	// 打印响应状态和响应体
	// logger.Debug(string(body))
	logger.Debug("test ok")
	return nil
}

func (prom *HttpWithPwd)TestURL(url string, user string, pwd string) (err error){

	// 创建一个新的 HTTP 请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {

		return
	}

	// 设置基本认证
	req.SetBasicAuth(user, pwd)

	// 创建一个 HTTP 客户端
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		// 20240722 larry fix 服务服务关掉之后的报错
		// Get "http://10.68.36.119:11112/metrics\": dial tcp 10.68.36.119:11112: connect: connection refused
		logger.Error(err.Error())
		_ = message.Feishu(fmt.Sprintf("operation %s failed", url))
		return nil
	}
	defer resp.Body.Close()

	// 检查响应状态码是否为200
	if resp.StatusCode != http.StatusOK {

		// 读取响应内容
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("读取响应内容失败:", err)
			return err
		}
		logger.Error(fmt.Sprintf("%s %d %s",url, resp.StatusCode, string(body)))
		message.Feishu("resp StatusCode failed")
		return nil
	}

	// 打印响应状态和响应
	//logger.Info(string(body))
	logger.Debug("test ok")
	return nil

}

func (my *MySQL)Test() error {

	my.Username = strings.Split(setting.ProSetting.MyUserPwd, ":::")[0]
	my.Password = strings.Split(setting.ProSetting.MyUserPwd, ":::")[1]
	//logger.Debug("user: pwd:", my.User, my.Pwd)
	MyConnStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", my.Username, my.Password, my.Host, my.Port, "information_schema")
	logger.Debug("MyConnStr:", MyConnStr)
	db, err := sql.Open("mysql", MyConnStr)
	if err != nil {
		if err != nil {
			return err
		}
		return nil
	}

	defer db.Close()
	// 检查数据库连接是否成功
	err = db.Ping()
	if err != nil {
		error_message := fmt.Sprintf("conn mysql error: %s", MyConnStr)
		logger.Error(error_message)
		_ = message.Feishu(error_message)
		return nil
	}
	logger.Debug("mysql test ok:", MyConnStr)
	return nil
}

func (rds *RedisServer)GetPass(config_file string) (err error) {

	if file.IsExist(config_file) {
		//logger.Debug("rds.Config:", rds.Config)
		redis_pass := fmt.Sprintf("cat %s|grep requirepass|tail -1|awk '{print $2}'", config_file)
		cmd := exec.Command("bash", "-c", redis_pass)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err = cmd.Run()
		outStr, errStr := strings.ReplaceAll(strings.ReplaceAll(string(stdout.Bytes()), "\n", ""), "\"", ""), string(stderr.Bytes())
		if err != nil {
			logger.Error("cmd.Run() failed with %s\n", errStr)
			return err
		}
		rds.Password = outStr
		return err
	} else
	{
		return errors.New(fmt.Sprintf("can't find redis config under %s", config_file))
	}
}

func (rds *RedisServer)Check() (err error) {

	ctx := context.Background()
	conn := fmt.Sprintf("%s:%d", rds.Host, rds.Port)
	logger.Debug(conn, fmt.Sprintf(" rds.Pwd:%s", rds.Password))
	// 20240723 larry 增加读redis超时避免检测失败
	rdb := redis.NewClient(&redis.Options{
		Addr: conn,
		Password: rds.Password,
		DB: 0,
		DialTimeout:  5 * time.Second,  // 连接超时
		ReadTimeout:  5 * time.Second,  // 读超时
		WriteTimeout: 5 * time.Second,  // 写超时
	})
	defer rdb.Close()
	_, err = rdb.Do(ctx, "ping").Result()
	if err != nil {
		err_mess := fmt.Sprintf("conn redis error: %s", conn)
		logger.Error(err_mess)
		_ = message.Feishu(err_mess)
		return nil
	}

	return
}

func (rds *RedisServer)Test() (err error) {

	fname := fmt.Sprintf("/etc/redis_%d.conf", rds.Port)
	err = rds.GetPass(fname)
	if err != nil {
		logger.Error("fname=", fname, " err=", err)
		return nil
	}
	err = rds.Check()
	if err != nil {

		return
	}
	logger.Debug("redis test ok")
	return

}

func (cod *CodisServer)Test() (err error) {

	find_config := fmt.Sprintf("find  /data0/codis* -name 'redis*.conf'|grep -v grep|grep %d", cod.RedisServer.Port)
	cmd := exec.Command("bash", "-c", find_config)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	config_file, errStr := strings.ReplaceAll(strings.ReplaceAll(string(stdout.Bytes()),"\n", ""), "\"", ""), string(stderr.Bytes())
	if err != nil {
		logger.Error("cmd.Run() failed with %s\n", errStr)
		return
	}
	logger.Debug(config_file)
	err = cod.GetPass(config_file)
	if err != nil {

		return
	}
	err = cod.Check()
	if err != nil {

		return
	}
	logger.Debug("codis test ok")
	return
}

func (zoo *Zookeeper)Test() (err error) {

	// 20240624 larry 修改
	// 是否可以通过配置文件
	zoo_url := fmt.Sprintf("%s:%d", zoo.Host ,zoo.Port)
	logger.Debug("zoo_url:", zoo_url)
	servers := []string{zoo_url}
	conn, _, err := zk.Connect(servers, time.Second * 5)
	if err != nil {
		logger.Error(fmt.Sprintf("url: %s %s", zoo_url, err.Error()))
		_ = message.Feishu(fmt.Sprintf("zookeeper %s test error", zoo_url))
		return
	}
	defer conn.Close()
	// 20240814 larry 使用Children替换 ChildrenW避免查询zookeeper阻塞
	//children, stat, _, err := conn.ChildrenW("/")
	children, stat, err := conn.Children("/")
	if err != nil {
		return
	}
	logger.Debug(fmt.Sprintf("children: %v stat: %v",children, stat))
	logger.Debug("zookeeper test ok")
	return
}

func (na *Nacos)Test() (err error) {

	url := fmt.Sprintf("http://%s:%d/actuator/prometheus", na.Host ,na.Port)
	logger.Debug("url:", url)
	return na.TestURL(url)
}

func (cal *CanalServer)Test() (err error) {

	// 是否可以通过配置文件
	// http://10.68.36.119:11112/metrics"
	url := fmt.Sprintf("http://%s:%d/metrics", cal.Host ,cal.Port)
	logger.Debug("url:", url)
	return cal.TestURL(url)
}

func (et *ETCD)Test() (err error) {

	url := fmt.Sprintf("http://%s:%d/metrics", et.Host ,et.Port)
	logger.Debug("url:", url)
	return et.TestURL(url)
}

func (mq *RabbitMQ)Test() (err error) {

	// mq: 不好测试
	// curl -u n9e_monitor:vkwticsjya9KFhoewit1xdFFslbJjoaz 172.30.75.21:15672/api/overview
	mq.Username = strings.Split(setting.ProSetting.RabbitUserPwd, ":::")[0]
	mq.Password = strings.Split(setting.ProSetting.RabbitUserPwd, ":::")[1]
	url := fmt.Sprintf("http://%s:%d/api/overview", mq.Host ,mq.Port)
	logger.Debug("url:", url, " user:", mq.Username, " pwd:", mq.Password)
	return mq.TestURL(url, mq.Username, mq.Password)

}

func (kae *KafkaExporter)Test() (err error) {
	// http://10.68.37.168:3002/metrics
	url := fmt.Sprintf("http://%s:%d/metrics", kae.Host ,kae.Port)
	logger.Debug("url:", url, "user:")
	return kae.TestURL(url)

}

func (es *ElasticSearch)Test() (err error) {

	// mq: 不好测试
	// curl -u elastic:uimjNYMFZwjSVGqJjZAo http://172.30.64.46:9200/_cat/nodes
	url := fmt.Sprintf("http://%s:%d/_cat/nodes", es.Host ,es.Port)
	es.Username = strings.Split(setting.ProSetting.ESUserPwd, ":::")[0]
	es.Password = strings.Split(setting.ProSetting.ESUserPwd, ":::")[1]
	logger.Debug("url:", url, "user:", es.Username, "pwd:", es.Password)
	return es.TestURL(url, es.Username, es.Password)

}

func (mgo *Mongo)Test() (err error) {

	// 20240624 larry
	// http://127.0.0.1:11112
	//   urls = ["http://localhost:11112/metrics"]
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mgo.Username = strings.Split(setting.ProSetting.MgoUserPwd, ":::")[0]
	mgo.Password = strings.Split(setting.ProSetting.MgoUserPwd, ":::")[1]
	mgo_url := fmt.Sprintf("mongodb://%s:%s@%s:%d/admin", mgo.Username, mgo.Password, mgo.Host, mgo.Port)
	logger.Debug("mgo_url:", mgo_url)
	option :=  options.Client().ApplyURI(mgo_url).SetConnectTimeout(5*time.Second)
	client, err := mongo.Connect(ctx, option)
	if err != nil {

		return
	}
	// 使用defer关键字确保在main函数结束时断开连接
	defer func() {
		if err := client.Disconnect(ctx); err != nil {

		}
		logger.Debug("Connection to MongoDB closed.")
	}()

	var result bson.M
	err = client.Database("admin").RunCommand(ctx, bson.D{{"buildInfo", 1}}).Decode(&result)
	if err != nil {
		return
	}

	version, ok := result["version"].(string)
	if !ok {
		return errors.New("MongoDB version not found")
	} else {
		logger.Debug(fmt.Sprintf("MongoDB version: %s", version))
	}

	is_big, err := pkg.IsMongoBig36(version)
	if err != nil {
		return
	}
	// 20240731 因为telegraf不能采集3.6以下的版本，所以需要捕获异常并处理。
	if !is_big {
		return errors.New("MongoDB >= 3.6")
	}

	return
}

func (v5 *Prom)GetServices() (err error) {

	// 除了端口存活，一旦校验不通过的服务，都会被过滤掉
	mys :=   []MySQL{}
	rdses := []RedisServer{}
	cods :=  []CodisServer{}
	rds_sentinels := []RedisSentinel{}
	mgos :=  []Mongo{}

	mqs :=   []RabbitMQ{}
	kafes := []KafkaExporter{}

	zoos :=  []Zookeeper{}
	nacs :=  []Nacos{}
	ets :=   []ETCD{}

	cans :=  []CanalServer{}
	ess :=   []ElasticSearch{}

	//is6, err := pkg.IsCentOS6()

	for _, middleware := range v5.MiddleWares {
		logger.Debug("v5.analyze.MiddleWares:",  middleware.DBCategory)

		err = middleware.PortTest()
		if err != nil {
			logger.Error("middleware.PortTest error:", err.Error())
			return err
		}
		switch {

		case middleware.DBCategory == "mysqld":
			my := &MySQL{}
			my.MiddleWare = middleware
			err = my.Test()
			if err != nil {
				logger.Error("my.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("my.Test error: %s", err.Error()))
				return nil
			}
			mys = append(mys, *my)
		case middleware.DBCategory == "redis-server":
			rds := &RedisServer{}
			rds.MiddleWare = middleware
			err = rds.Test()
			if err != nil {
				logger.Error("rds.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("rds.Test error: %s", err.Error()))
				return nil
			}
			rdses = append(rdses, *rds)
		case middleware.DBCategory == "codis-server":
			rds := &CodisServer{}
			rds.MiddleWare = middleware
			err = rds.Test()
			if err != nil {
				logger.Error("Codis.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("Codis.Test error: %s", err.Error()))
				return nil
			}
			cods = append(cods, *rds)
		case middleware.DBCategory == "redis-sentinel":
			// && is6 == false
			sentinel := &RedisSentinel{}
			sentinel.MiddleWare = middleware
			rds_sentinels = append(rds_sentinels, *sentinel)
		case middleware.DBCategory == "mongod":
			mgo := &Mongo{}
			mgo.MiddleWare = middleware
			err = mgo.Test()
			if err != nil {
				if err.Error() == "MongoDB >= 3.6"{
					logger.Warn("telegraf requires MongoDB version >= 3.6, skip")
				} else {
					logger.Error("mgo.Test error:", err.Error())
					message.Feishu(fmt.Sprintf("mgo.Test error: %s", err.Error()))
				}
				return nil

			}
			mgos = append(mgos, *mgo)
		case middleware.DBCategory == "beam.smp":
			mq := &RabbitMQ{}
			mq.MiddleWare = middleware
			err = mq.Test()
			if err != nil {
				logger.Error("mq.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("mq.Test error: %s", err.Error()))
				return nil
			}
			mqs = append(mqs, *mq)
		case middleware.DBCategory == "kafka_exporter":
			kafe := &KafkaExporter{}
			kafe.MiddleWare = middleware
			err = kafe.Test()
			if err != nil {
				logger.Error("kafe.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("kafe.Test error: %s", err.Error()))
				return nil
			}
			kafes = append(kafes, *kafe)
		case middleware.DBCategory == "zookeeper":
			zoo := &Zookeeper{}
			zoo.MiddleWare = middleware
			err = zoo.Test()
			if err != nil {
				logger.Error("zoo.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("zoo.Test error: %s", err.Error()))
				return nil
			}
			zoos = append(zoos, *zoo)
		case middleware.DBCategory == "nacos":
			// && is6 == false
			nac := &Nacos{}
			nac.MiddleWare = middleware
			err = nac.Test()
			if err != nil {
				logger.Error("nac.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("nac.Test error: %s", err.Error()))
				return nil
			}
			nacs = append(nacs, *nac)
		case middleware.DBCategory == "canal-server":
			// && is6 == false
			can := &CanalServer{}
			can.MiddleWare = middleware
			err = can.Test()
			if err != nil {
				logger.Error("can.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("can.Test error: %s", err.Error()))
				return nil
			}
			cans = append(cans, *can)
		case middleware.DBCategory == "es":
			es := &ElasticSearch{}
			es.MiddleWare = middleware
			err = es.Test()
			if err != nil {
				logger.Error("es.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("es.Test error: %s", err.Error()))
				return nil
			}
			ess = append(ess, *es)
		case middleware.DBCategory == "etcd":
			//  && is6 == false
			et := &ETCD{}
			et.MiddleWare = middleware
			err = et.Test()
			if err != nil {
				logger.Error("et.Test error:", err.Error())
				message.Feishu(fmt.Sprintf("et.Test error: %s", err.Error()))
				return nil
			}
			ets = append(ets, *et)

		}

	}

	v5.MySQLs = mys
	v5.Redises = rdses
	v5.CodisServeres = cods
	v5.RedisSentinels = rds_sentinels
	v5.Mongos = mgos
	v5.RabbitMQs = mqs
	v5.KafkaEs = kafes
	v5.Zookeepers = zoos
	v5.Nacoses = nacs
	v5.Etcds = ets
	v5.Canals = cans
	v5.Elastics = ess
	return nil
}
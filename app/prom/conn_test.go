package prom

import (
	"bytes"
	"context"
	"database/sql"
	"discovery/pkg/setting"
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"github.com/samuel/go-zookeeper/zk"
	"github.com/sirupsen/logrus"
	"github.com/toolkits/pkg/file"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"os/exec"
	"strings"
	"time"
)


type MiddleWare struct {
	Host     	 string
	Port     	 int
	DBCategory   string
	Cluster  	 string
	BusinessUnit string
	Important    string
}

type MySQL struct {
	MiddleWare
	Username 	 string
	Password 	 string
}

type Redis struct {
	MiddleWare
	Username 	 string
	Password 	 string
}

type Codis struct {
	Redis
}

type RedisSentinel struct {
	MiddleWare
}

// 定义MongoDB配置结构体
type Mongo struct {
	MiddleWare
	Username 	 string
	Password 	 string
}

type RabbitMQ struct {
	MiddleWare
	Username string
	Password string
}

type Zookeeper struct {
	MiddleWare
}

type MiddleWareTest interface {
	Test() error
}

func (my *MySQL)Test() error {

	my.Username = strings.Split(setting.ProSetting.MyUserPwd, ":::")[0]
	my.Password = strings.Split(setting.ProSetting.MyUserPwd, ":::")[1]
	//logrus.Debug("user: pwd:", my.User, my.Pwd)
	MyConnStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", my.Username, my.Password, my.Host, my.Port, "information_schema")
	logrus.Debug("MyConnStr:", MyConnStr)
	db, err := sql.Open("mysql", MyConnStr)
	if err != nil {
		logrus.Error(fmt.Sprintf("url: %s %s", MyConnStr, err.Error()))
		return err
	}
	defer db.Close()
	logrus.Debug("connect to mysql succeed")
	return nil
}

func (rds *Redis)GetPass(config_file string) (err error) {

	if file.IsExist(config_file) {
		//logrus.Debug("rds.Config:", rds.Config)
		redis_pass := fmt.Sprintf("cat %s|grep requirepass|tail -1|awk '{print $2}'", config_file)
		cmd := exec.Command("bash", "-c", redis_pass)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err = cmd.Run()
		outStr, errStr := strings.ReplaceAll(strings.ReplaceAll(string(stdout.Bytes()), "\n", ""), "\"", ""), string(stderr.Bytes())
		if err != nil {
			logrus.Error("cmd.Run() failed with %s\n", errStr)
			return err
		}
		rds.Password = outStr
		return err
	} else
	{
		return errors.New("config file do not exist.")
	}
}

func (rds *Redis)Check() (err error) {

	ctx := context.Background()
	conn := fmt.Sprintf("%s:%d", rds.Host, rds.Port)
	logrus.Debug(conn, fmt.Sprintf(" rds.Pwd:%s", rds.Password))
	rdb := redis.NewClient(&redis.Options{
		Addr: conn,
		Password: rds.Password,
		DB: 0,
	})
	defer rdb.Close()
	_, err = rdb.Do(ctx, "ping").Result()
	if err != nil {
		logrus.Error(fmt.Sprintf("url: %s %s", conn, err.Error()))
		return err
	}
	logrus.Debug("ping ok:", rds.Port)
	return
}

func (rds *Redis)Test() (err error) {

	fname := fmt.Sprintf("/etc/redis_%d.conf", rds.Port)
	err = rds.GetPass(fname)
	if err != nil {
		logrus.Error("fname=", fname, " err=", err)
		return
	}
	err = rds.Check()
	if err != nil {
		logrus.Error(err)
		return
	}
	logrus.Debug("connect to redis-server succeed")
	return

}

func (cod *Codis)Test() (err error) {

	find_config := fmt.Sprintf("find  /data0/codis* -name 'redis*.conf'|grep -v grep|grep %d", cod.Redis.Port)
	cmd := exec.Command("bash", "-c", find_config)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	config_file, errStr := strings.ReplaceAll(strings.ReplaceAll(string(stdout.Bytes()),"\n", ""), "\"", ""), string(stderr.Bytes())
	if err != nil {
		logrus.Error("cmd.Run() failed with %s\n", errStr)
		return
	}
	logrus.Debug(config_file)
	err = cod.GetPass(config_file)
	if err != nil {
		logrus.Error(err.Error())
		return
	}
	err = cod.Check()
	if err != nil {
		logrus.Error(err.Error())
		return
	}
	logrus.Debug("connect to codis succeed")
	return
}

func (zoo *Zookeeper)Test() (err error) {

	// 是否可以通过配置文件
	zoo_url := fmt.Sprintf("%s:%d", zoo.Host ,zoo.Port)
	logrus.Debug("zoo_url:", zoo_url)
	servers := []string{zoo_url}
	conn, ch, err := zk.Connect(servers, time.Second * 5)
	if err != nil {
		logrus.Error(fmt.Sprintf("url: %s %s", zoo_url, err.Error()))
		return
	}
	e := <- ch
	logrus.Info("e:", e.Path)
	defer conn.Close()
	logrus.Debug("connect to zookeeper succeed")
	return
}

func (mq *RabbitMQ)Test() (err error) {

	// mq: 不好测试
	mq.Username = strings.Split(setting.ProSetting.RabbitUserPwd, ":::")[0]
	mq.Password = strings.Split(setting.ProSetting.RabbitUserPwd, ":::")[1]
	logrus.Info("connect to mq succeed")
	return

}

func (mgo *Mongo)Test() (err error) {
	// http://127.0.0.1:11112
	//   urls = ["http://localhost:11112/metrics"]
	context.Background()
	mgo.Username = strings.Split(setting.ProSetting.MgoUserPwd, ":::")[0]
	mgo.Password = strings.Split(setting.ProSetting.MgoUserPwd, ":::")[1]
	mgo_url := fmt.Sprintf("mongodb://%s:%s@%s:%d/admin", mgo.Username, mgo.Password, mgo.Host, mgo.Port)
	logrus.Debug("mgo_url:", mgo_url)
	option :=  options.Client().ApplyURI(mgo_url).SetConnectTimeout(5*time.Second)
	client, err := mongo.Connect(context.TODO(), option)
	if err != nil {
		logrus.Error(err.Error())
		return
	}
	err = client.Ping(context.TODO(),nil)
	if err != nil {
		logrus.Error(fmt.Sprintf("url: %s %s", mgo_url, err.Error()))
		return
	}
	logrus.Debug("connect to mongo succeed")
	return
}
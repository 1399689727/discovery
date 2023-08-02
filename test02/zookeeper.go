package main

import (
	"fmt"
	"github.com/samuel/go-zookeeper/zk"
	"github.com/sirupsen/logrus"
	"time"
)

func main() {

	// 是否可以通过配置文件
	servers := []string{"10.9.10.18:2181"}

	conn, ch, err := zk.Connect(servers, time.Second * 5)
	if err != nil {
		logrus.Info("err:", err)
	}

	e := <- ch
	defer conn.Close()
	logrus.Info("e:", e.Path)

	childs, stat, err := conn.Children("/zookeeper/config")
	fmt.Println(stat)
	fmt.Println(err.Error())
	fmt.Println(childs)
	fmt.Println(childs)

}
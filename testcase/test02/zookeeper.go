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

	conn, _, err := zk.Connect(servers, time.Second * 5)
	if err != nil {
		logrus.Info("err:", err)
	}
	defer conn.Close()
	children, stat, _, err := conn.ChildrenW("/")
	if err != nil {
		logrus.Error(err.Error())
	}
	fmt.Println(fmt.Sprintf("children: %v stat: %v",children, stat))
	//e := <-ch

	//logrus.Info("e:", e.Path)


}
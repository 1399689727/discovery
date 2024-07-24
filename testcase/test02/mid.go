package main

import (
	"github.com/sirupsen/logrus"
	"net"
	"strconv"
)


type MiddleWare struct {
	Host     	 string
	Port     	 int
	DBCategory   string
	Cluster  	 string
	BusinessUnit string
	Important    string
}


func (mid *MiddleWare)Test() error {

	port := strconv.Itoa(mid.Port)
	address := net.JoinHostPort(mid.Host, port)

	// 连接到服务器
	conn, err := net.Dial("tcp", address)
	if err != nil {
		logrus.Error("telnet error:", err)
		return err
	}
	defer conn.Close()
	logrus.Info("Connected to ", address)
	return nil
}


func main() {

	mid := &MiddleWare{}
	mid.Important = "2"
	mid.DBCategory = "nacos"
	mid.Host = "172.30.75.37"
	mid.Port = 7848
	mid.BusinessUnit = "testB"
	mid.Cluster = "testC"

	mid.Test()
}
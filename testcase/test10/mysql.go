package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/sirupsen/logrus"
	"os"
)




func main() {

	Username := "zbxmonitor"
	Password := "e7yungtztj7rcEaecMe"
	//logger.Debug("user: pwd:", my.User, my.Pwd)
	MyConnStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", Username, Password, "172.30.65.37", 3316, "information_schema")
	logrus.Info("MyConnStr:", MyConnStr)
	db, err := sql.Open("mysql", MyConnStr)
	if err != nil {
		logrus.Error(fmt.Sprintf("url: %s %s", MyConnStr, err.Error()))
		os.Exit(1)
	}
	defer db.Close()
	// 检查数据库连接是否成功
	err = db.Ping()
	if err != nil {
		logrus.Error(err.Error())
		os.Exit(1)
	}
	fmt.Println("Successfully connected to the database")
	logrus.Info("mysql test ok:", MyConnStr)
	os.Exit(0)
}
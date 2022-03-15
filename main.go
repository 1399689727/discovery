
package main

import (
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/n9e"
	"git.tigerbrokers.net/sunlong/discovery/category"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"github.com/alecthomas/kingpin"
	"fmt"
)


func main() {

	// go run main.go  -i 172.30.65.37 -e gz
	setting.Setup()
	logging.Setup()

	force := kingpin.Flag("force", "force").Short('f').Default("0").Int()
	kingpin.Parse()

	n9e := &n9e.N9e{}
	category := &category.Category{}

	// go run main.go -f 1

	// 获取env和IP信息
	fmt.Println("**********************************************************")
	fmt.Println(fmt.Sprintf("env: %s \nip: %s", setting.AppSetting.ENV, setting.AppSetting.IP))
	n9e.SetEnv(setting.AppSetting.ENV, setting.AppSetting.IP)
	// 生成需要维护的服务：维护自动端口监控、维护N9E的数据库分支
	err := category.GetService(n9e, *force)
	if err != nil {
		logging.Error(err.Error())
	}

	
	n9e.SetNodes(*force)
	// 如果id为0，需要重新获取
	n9e.GetHostId()
	// 获取在挂的branch
	n9e.GetNodes()

}

package main

import (
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/category"
	"git.tigerbrokers.net/sunlong/discovery/monitor"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"github.com/alecthomas/kingpin"
)


func main() {

	// go run main.go  -i 172.30.65.37 -e gz
	setting.Setup()
	logging.Setup()
	// 0 select
	// 1 update
	// 2 force
	// 3 clean

	CmdType := kingpin.Flag("cmd", "cmd 0 select(default); 1 update; 2 force update; 3 delete;").Short('c').Default("0").Int()
	kingpin.Parse()

	monitor := &monitor.N9e{}
	category := &category.Category{}
	// 获取env和IP信息
	fmt.Println("***************env and ip*********************")
	fmt.Println(fmt.Sprintf("env: %s \nip: %s", setting.AppSetting.ENV, setting.AppSetting.IP))

	//logging.Error([]int{11,22})
	monitor.SetEnv(setting.AppSetting.ENV, setting.AppSetting.IP)

	// 分析DB机器上需要被监控的服务
	err := category.Run(monitor)

	if err != nil {
		logging.Error(err.Error())
	}
	// 
	monitor.Run(*CmdType)

}
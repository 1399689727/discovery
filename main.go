
package main

import (
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/n9e"
	"git.tigerbrokers.net/sunlong/discovery/category"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"github.com/alecthomas/kingpin"
)


func main() {

	// go run main.go  -i 172.30.65.37 -e gz
	setting.Setup()
	logging.Setup()

	force := kingpin.Flag("force", "force").Short('f').Default("0").Int()
	//ip    :=  kingpin.Flag("ip", "ip").Short('i').Required().String()
	//env   := kingpin.Flag("env", "env").Short('e').Required().String()
	kingpin.Parse()

	client := &n9e.Server{}
	category := &category.Category{}

	//logging.Info("env:", *env, "ip:",  *ip)
	// 获取env和IP信息
	client.SetEnv(setting.AppSetting.ENV, setting.AppSetting.IP)


	logging.Info("update port monitor and get n9e updating branch")
	// 生成待更新的n9e分支
	category.Template = client.Template
	err := category.GetServices()
	if err != nil {
		logging.Error(err.Error())
	}
	category.SetBranchs()
	category.Write(*force)

	// 更新n9e
	logging.Info("update n9e")
	client.UpdateBranches = category.UpdateBranches
	logging.Info("UpdateBranches:", client.UpdateBranches)
	client.TransferBranchesToURL()
	logging.Info(client.URLSlice)
	client.PostHosts()

}
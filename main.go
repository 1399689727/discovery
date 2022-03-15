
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

	client := &n9e.Server{}
	category := &category.Category{}

	// go run main.go -f 1

	// 获取env和IP信息
	fmt.Println("**********************************************************")
	fmt.Println(fmt.Sprintf("env: %s \n ip: %s", setting.AppSetting.ENV, setting.AppSetting.IP))
	client.SetEnv(setting.AppSetting.ENV, setting.AppSetting.IP)
	logging.Info("update port monitor and get n9e updating branch")
	// 同步监控列表
	category.Template = client.Template
	// 更新监控的JAVA列表
	category.JAVA()

	// 生成需要维护的服务：维护自动端口监控、维护N9E的数据库分支
	err := category.GetServices()
	if err != nil {
		logging.Error(err.Error())
	}
	// 生成自动端口监控
	category.SetServer(*force)
	// 获取id，可能之前没有挂载，赋值0
	client.GetLeafId()
	// 获取在挂的branch
	client.GetBranches()
	if *force == 1 {

		logging.Info("force:", *force)

		// 删除老挂载
		client.CleanBranches()
		// 如果id为0，需要重新获取
		client.GetLeafId()
		// 获取在挂的branch
		client.GetBranches()
	}

	// 生成N9E待更新的分支
	category.SetN9e()
	// 更新n9e
	logging.Info("update n9e")
	client.UpdateBranches = category.UpdateBranches
	logging.Info("UpdateBranches:", client.UpdateBranches)
	client.TransferBranchesToURL()
	logging.Info(client.URLSlice)
	client.AddBranches()
	// 如果id为0，需要重新获取
	client.GetLeafId()
	// 获取在挂的branch
	client.GetBranches()

}
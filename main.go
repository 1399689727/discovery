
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
	kingpin.Parse()

	client := &n9e.Server{}
	category := &category.Category{}

	// go run main.go -f 1

	//logging.Info("env:", *env, "ip:",  *ip)
	// 获取env和IP信息
	client.SetEnv(setting.AppSetting.ENV, setting.AppSetting.IP)

	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	//              https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&query=172.30.65.37
	// Request Method: GET
	//
	//limit: 10
	//p: 1
	//query: 172.30.65.36
	//
	// {"dat":{"list":[
	// {"id":1766,"uuid":"host-1771","ident":"172.30.65.36","name":"gz-vm-30-65-36","labels":"","note":"[db-devops]:gz-devops-172.30.65.241:3306(m)",
	// "extend":"{\"cpu\":\"8\",\"disk\":\"614Gi\",\"mem\":\"31Gi\"}","cate":"physical","tenant":"inner","last_updated":"2021-11-19T22:33:33+08:00"}],
	// "total":1},"err":""}

	// 	https://n9e-cn.tigerbrokers.net/api/rdb/node/


	// unbind
	// https://n9e-cn.tigerbrokers.net/api/rdb/node/2326/resources/unbind
	// post
	// {ids: [1773]}
    // ids: [1773]


	logging.Info("update port monitor and get n9e updating branch")
	// 生成待更新的n9e分支
	category.Template = client.Template
	category.JAVA()
	err := category.GetServices()
	if err != nil {
		logging.Error(err.Error())
	}
	category.SetN9e()
	logging.Info("force:", *force)
	category.SetServer(*force)

	// 更新n9e
	logging.Info("update n9e")
	client.UpdateBranches = category.UpdateBranches
	logging.Info("UpdateBranches:", client.UpdateBranches)
	client.TransferBranchesToURL()
	logging.Info(client.URLSlice)
	client.PostHosts()
	// 获取id
	client.GetId()
}
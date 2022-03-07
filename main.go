
package main

import (
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/n9e"
	"git.tigerbrokers.net/sunlong/discovery/category"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"flag"
)



func main() {


	// env： us, gz
	// ip
	//env := "gz"
	//ip := "172.30.65.67"

	setting.Setup()
	fmt.Println(setting.AppSetting.IP)

	var ip, env string
	var force bool

	flag.StringVar(&ip, "ip", "", "本机IP")
	flag.StringVar(&env, "env", "", "N9E服务器")
	flag.Parse()
	//ip := setting.AppSetting.IP
	//env := setting.AppSetting.ENV

	force = false
	client := &n9e.Server{}
	category := &category.Category{}

	fmt.Println("get n9e env and ip")
	// 获取n9e和IP信息
	client.SetEnv(env, ip)

	fmt.Println("update port monitor and get n9e updating branch")
	// 生成待更新的n9e分支
	category.Template = client.Template
	err := category.GetServices()
	if err != nil {
		fmt.Println(err.Error())
	}
	category.SetBranchs()
	category.Write(force)

	// 更新n9e
	fmt.Println("update n9e")
	client.UpdateBranches = category.UpdateBranches
	fmt.Println("UpdateBranches:", client.UpdateBranches)
	client.TransferBranchesToURL()
	fmt.Println(client.URLSlice)
	client.PostHosts()

}
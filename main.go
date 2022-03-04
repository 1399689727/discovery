
package main

import (
"fmt"
"github.com/1399689727/n9e_register/n9e"
"github.com/1399689727/n9e_register/category"
)




func main() {


	// env： us, gz
	// ip
	env := "gz"
	ip := "172.30.65.67"
	force := false
	client := &n9e.Server{}
	category := &category.Category{}

	fmt.Println("get n9e env and ip")
	// 获取n9e和IP信息
	client.SetEnv(env, ip)

	fmt.Println("update port monitor and get n9e updating branch")
	// 生成待更新的n9e分支
	category.Template = client.Template
	category.GetServices()
	category.SetBranchs()
	category.Write(force)

	// 更新n9e
	fmt.Println("update n9e")
	client.UpdateBranches = category.UpdateBranches
	client.TransferBranchesToURL()
	client.PostHosts()

}
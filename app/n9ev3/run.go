package n9ev3

import (
	"discovery/env"
	"fmt"
	"github.com/sirupsen/logrus"
	"strings"
)


type N9eV3 struct {
	Config 							*env.N9eConfig
	N9eBranchIdMap        			map[int]int
	PidServicePortMap       		map[string][]int    // 出参： pid service = port list
}


// 迁移到app-n9ev3
func (bran *N9eV3)getBranchId() error {


	// 生成需要插入的n9e branch的记录
	var branch int
	//logrus.Info("ana.NetstatServiceMap:", ana.NetstatServiceMap)
	// 生成待更新的分支

	ServiceMap := map[string]int{}
	// 20230316，修复注册到n9e v3失败;
	for pid_service, _ := range bran.PidServicePortMap {
		ServiceMap[strings.Split(pid_service, ":::")[1]] = 0
	}
	// ServiceMap: map[13762:0 19679:0 28519:0 29059:0 3679:0]
	fmt.Println("ServiceMap:", ServiceMap)

	currService := make(map[int]int)
	for service, _ := range ServiceMap {
		branch = bran.Config.ServiceBranchMap[service]
		if branch > 0 {
			logrus.Debug("branch:", branch)
			currService[branch] = 0
		}
	}
	bran.N9eBranchIdMap = currService
	logrus.Debug("currService:", currService)
	return nil

}

func (bran *N9eV3)Entrance() error {

	// 0 select
	// 1 update
	// 2 force
	// 3 clean

	err := bran.getBranchId()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	bas := N9eBase{}
	bas.PrefixURL = bran.Config.PrefixURL
	bas.Token = bran.Config.Token
	bas.Hosts = bran.Config.Hosts
	bas.PostfixURL = bran.Config.PostfixURL

	p := &Port{}
	p.ServicePidPortsMap = bran.PidServicePortMap
	p.CmdType = bran.Config.CmdType
	err = p.Run()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	t := Tenant{}
	t.N9eBase = bas
	err = t.Run()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	fmt.Println("***************old mount list*********************")
	que := &Query{}
	que.N9eBase = bas
	que.Root = bran.Config.RootNode
	que.ManualServiceBranchMap = bran.Config.ManualServiceBranchMap

	err = que.Run()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	// query之后才能拿到hostId
	bas.HostId = que.HostId
	if (bran.Config.CmdType == "delete" || bran.Config.CmdType == "update_force") && que.HostId > 0 {
		// 删除老挂载
		cle := &Clean{}
		cle.N9eBase = bas
		cle.DeleteNodes = que.DelNodes
		err = cle.Run()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
	}
	if bran.Config.CmdType == "update" || bran.Config.CmdType == "update_force" {
		add := &Add{}
		add.N9eBase = bas
		add.UpdateNodes = bran.N9eBranchIdMap
		err = add.Run()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
	}
	fmt.Println("***************new mount list*********************")

	err = que.Run()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	return nil
}
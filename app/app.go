package app

import (
	"discovery/anaylze"
	"discovery/app/n9ev3"
	"discovery/app/n9ev5"
	"discovery/env"
	"github.com/sirupsen/logrus"
)



func Run(config *env.N9eConfig) (err error) {

	ana  := &anaylze.Analyze{}
	ana.ServiceBranchMap = config.ServiceBranchMap
	ana.JAVAFeatureServiceMap = config.JAVAFeatureServiceMap

	// 分析DB机器上需要被监控的服务；
	if err = ana.Run(); err != nil {
		logrus.Error(err.Error())
		return
	}

	// toDo: 需要改成post接口；
	// 记录到mysql数据库，支持增量；
	// 20230522 支持记录到records表的方式为：删除；增加；删除后增加；仅查询不增加；
	r := &anaylze.Record{}
	r.MyConnStr = config.MyConnStr
	r.PidServicePortMap = ana.PidServicePortMap
	r.Config = config
	err = r.Run()
	if err != nil {
		logrus.Error(err.Error())
		return
	}

	// n9e v3
	logrus.Info("n9e v3..")
	n9ev3 := &n9ev3.N9eV3{}
	n9ev3.Config = config
	n9ev3.PidServicePortMap = r.NewPidServicePortMap
	if err = n9ev3.Entrance(); err != nil {
		logrus.Error(err.Error())
		return
	}

	// n9e v5
	logrus.Info("n9e v5..")
	n9ev5 := &n9ev5.N9eV5{}
	n9ev5.Config = config
	n9ev5.PidServicePortMap = r.NewPidServicePortMap
	if err = n9ev5.Entrance(); err != nil {
		logrus.Error(err.Error())
		return
	}


	return nil

}


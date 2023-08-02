package env

import (
	"discovery/pkg/setting"
	"fmt"
	"github.com/sirupsen/logrus"
	"strconv"
	"strings"
)

type N9eBase struct {
	Token			  string
	PrefixURL         string
	PostfixURL        string
	Hosts             map[string]interface{}
	HostId            int
}

type RootNode struct {
	ID          int   		 `json:id`
	PATH        string		 `json:"path""`
}



type N9eConfig struct {
	N9eBase
	CmdType   						string
	RootNode  						RootNode
	MyConnStr 						string
	JAVAFeatureServiceMap      		map[string]string    //  2181:zookeeper|9092:kafka|11111:canal
	ServiceBranchMap      			map[string]int
	ManualServiceBranchMap    		map[string]int

}


func SetEnv(env string, ip string, cmd_type string)  (*N9eConfig, error) {

	n9e_config := &N9eConfig{}
	n9e_config.CmdType = cmd_type
	n9e_config.PostfixURL = "/resources/bind"
	//n9e_config.PrefixURL = "https://n9e_config-cn.tigerbrokers.net/api/rdb/node/"
	n9e_config.ServiceBranchMap = make(map[string]int)
	n9e_config.ManualServiceBranchMap = make(map[string]int)
	var N9eBranches string

	if env == "gz" {

		n9e_config.PrefixURL = setting.GzSetting.URL
		n9e_config.Token = setting.GzSetting.TOKEN
		N9eBranches = setting.GzSetting.N9eBranches
		n9e_config.RootNode.PATH = setting.GzSetting.PATH
		db_id, _ := strconv.Atoi(setting.GzSetting.DBID)
		n9e_config.RootNode.ID = db_id
		n9e_config.MyConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.GzSetting.User, setting.GzSetting.Pwd, setting.GzSetting.ConnString, setting.GzSetting.Port, setting.GzSetting.DB)

	} else if env == "us" {

		n9e_config.PrefixURL = setting.UsSetting.URL
		n9e_config.Token = setting.UsSetting.TOKEN
		N9eBranches = setting.UsSetting.N9eBranches
		n9e_config.RootNode.PATH = setting.UsSetting.PATH
		db_id, _ := strconv.Atoi(setting.UsSetting.DBID)
		n9e_config.RootNode.ID = db_id
		n9e_config.MyConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.UsSetting.User, setting.UsSetting.Pwd, setting.UsSetting.ConnString, setting.UsSetting.Port, setting.UsSetting.DB)
	}
	// 手工维护的n9e节点
	logrus.Debug("setting.AppSetting.ManualNodes:", setting.AppSetting.ManualN9eBranches)
	for _, val  := range strings.Split(setting.AppSetting.ManualN9eBranches, "|") {
		logrus.Debug("val:", val)
		n9e_config.ManualServiceBranchMap[val] = 0
	}
	// 自动维护的n9e节点
	for _, service_branch_id  := range strings.Split(N9eBranches, "|") {
		service := strings.Split(service_branch_id, ":")[0]
		branch_id, _ := strconv.Atoi(strings.Split(service_branch_id, ":")[1])
		n9e_config.ServiceBranchMap[service] = branch_id
	}

	// java feature
	java_map := make(map[string]string)
	for _, val  := range strings.Split(setting.AppSetting.JAVAFeature, "|") {
		feature := strings.Split(val, ":")[0]
		service := strings.Split(val, ":")[1]
		java_map[feature] = service
	}

	n9e_config.JAVAFeatureServiceMap = java_map

	logrus.Debug("n9e_config.JAVAFeatureServiceMap:", n9e_config.JAVAFeatureServiceMap)
	logrus.Debug("n9e_config.ServiceBranchMap:", n9e_config.ServiceBranchMap)
	logrus.Debug("n9e_config.PrefixURL: ", n9e_config.PrefixURL, "n9e_config.Token: ", n9e_config.Token)

	host := make(map[string]interface{})
	host["FIELD"] = "ident"
	host["ITEMS"] = []string{ip}
	n9e_config.Hosts = host
	logrus.Debug("hosts:", n9e_config.Hosts)
	return n9e_config, nil
}


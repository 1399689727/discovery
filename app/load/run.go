package load

import (
	"discovery/pkg/setting"
	"fmt"
	"strconv"
	"strings"
)

type BaseConfig struct {
	SwitchOn						string
	CmdType   						string
	MyConnStr 						string
	//ServiceBranchMap    	 		map[string]int	         // service port
	JAVAFeatureServiceMap      		map[string]string        // 2181:zookeeper|9092:kafka|11111:canal
}

type PromConfig struct {
	Config *BaseConfig
}

type N9eConfig struct {
	Config *BaseConfig
	N9eBase
	RootNode
	ServiceBranchMap      			map[string]int
	ManualServiceBranchMap    		map[string]int

}

type N9eBase struct {
	Token			  string
	PrefixURL         string
	Hosts             map[string]interface{}
}

type RootNode struct {
	ID          int   		 `json:id`
	PATH        string		 `json:"path"`
}

func LoadBaseConfig(cmd_type string) (*BaseConfig, error) {

	basec := &BaseConfig{}
	basec.SwitchOn = setting.AppSetting.SwitchOn
	basec.CmdType = cmd_type
	basec.MyConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.AppSetting.User, setting.AppSetting.Pwd, setting.AppSetting.ConnString, setting.AppSetting.Port, setting.AppSetting.DB)

	java_map := make(map[string]string)
	// java feature
	for _, val  := range strings.Split(setting.AppSetting.JAVAFeature, "|") {
		feature := strings.Split(val, ":")[0]
		service := strings.Split(val, ":")[1]
		java_map[feature] = service
	}

	basec.JAVAFeatureServiceMap = java_map

	return basec, nil
}

func LoadPromConfig(basec *BaseConfig)  (*PromConfig, error){

	prom_config := &PromConfig{}
	prom_config.Config = basec
	return prom_config, nil
}

func LoadN9eConfig(basec *BaseConfig)  (*N9eConfig, error) {

	n9e_config := &N9eConfig{}
	n9e_config.Config = basec

	// root信息：gz和us 都不一样
	root := RootNode{}
	root.PATH =  setting.N9eSetting.N9ePATH
	db_id, _ := strconv.Atoi(setting.N9eSetting.N9eDBID)
	root.ID  = db_id
	n9e_config.RootNode = root

	n9ebase := N9eBase{}
	n9ebase.PrefixURL = setting.N9eSetting.N9eURL
	n9ebase.Token = setting.N9eSetting.N9eTOKEN
	host := make(map[string]interface{})
	host["FIELD"] = "ident"
	host["ITEMS"] = []string{setting.AppSetting.IP}
	n9ebase.Hosts = host
	n9e_config.N9eBase = n9ebase

	db_map := make(map[string]int)
	db_manual_map := make(map[string]int)
	// n9e branches
	for _, service_branch_id  := range strings.Split(setting.N9eSetting.N9eBranches, "|") {
		service := strings.Split(service_branch_id, ":")[0]
		branch_id, _ := strconv.Atoi(strings.Split(service_branch_id, ":")[1])
		db_map[service] = branch_id
	}
	// n9e manual branches
	// logrus.Debug("setting.AppSetting.ManualNodes:", setting.N9eSetting.N9eManualBranches)
	for _, val  := range strings.Split(setting.N9eSetting.N9eManualBranches, "|") {
		// logrus.Debug("val:", val)
		db_manual_map[val] = 0
	}

	n9e_config.ServiceBranchMap = db_map
	n9e_config.ManualServiceBranchMap = db_manual_map

	// logrus.Debug("hosts:", n9e_config.Hosts)
	return n9e_config, nil
}


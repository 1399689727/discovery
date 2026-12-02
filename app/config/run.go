package config

import (
	"discovery/pkg/setting"
	"strconv"
	"strings"
)

type BaseConfig struct {
	SwitchOn              string
	CmdType               string
	PidServiceHisFile     string
	MyConnStr             string
	JAVAFeatureServiceMap map[string]string // 2181:zookeeper|9092:kafka|11111:canal
}

type TelegrafConfig struct {
	Config *BaseConfig
}

type N9eConfig struct {
	Config *BaseConfig
	N9eBase
	RootNode
	ServiceBranchMap       map[string]int
	ManualServiceBranchMap map[string]int
}

type N9eBase struct {
	Token        string
	PrefixURL    string
	Hosts        map[string]interface{}
	N9eAGENT     string
	N9eFREQUENCE int
}

type RootNode struct {
	ID   int    `json:id`
	PATH string `json:"path"`
}

func LoadBaseConfig(cmdType string) (*BaseConfig, error) {

	basec := &BaseConfig{}
	basec.SwitchOn = setting.AppSetting.SwitchOn
	basec.CmdType = cmdType
	javaMap := make(map[string]string)
	// java feature
	for _, val := range strings.Split(setting.AppSetting.JAVAFeature, "|") {
		feature := strings.Split(val, ":")[0]
		service := strings.Split(val, ":")[1]
		javaMap[feature] = service
	}

	basec.JAVAFeatureServiceMap = javaMap
	basec.PidServiceHisFile = setting.AppSetting.PidServiceHisFile

	return basec, nil
}

func LoadTelegrafConfig(basec *BaseConfig) (*TelegrafConfig, error) {

	promConfig := &TelegrafConfig{}
	promConfig.Config = basec
	return promConfig, nil
}

func LoadN9eConfig(basec *BaseConfig) (*N9eConfig, error) {

	n9eConfig := &N9eConfig{}
	n9eConfig.Config = basec

	// root信息：gz和us 都不一样
	root := RootNode{}
	root.PATH = setting.N9eSetting.N9ePATH
	dbId, _ := strconv.Atoi(setting.N9eSetting.N9eDBID)
	root.ID = dbId
	n9eConfig.RootNode = root

	n9ebase := N9eBase{}
	n9ebase.PrefixURL = setting.N9eSetting.N9eURL
	n9ebase.Token = setting.N9eSetting.N9eTOKEN
	n9ebase.N9eAGENT = setting.N9eSetting.N9eAGENT
	n9ebase.N9eFREQUENCE = setting.N9eSetting.N9eFREQUENCE
	host := make(map[string]interface{})
	host["FIELD"] = "ident"
	host["ITEMS"] = []string{setting.AppSetting.IP}
	n9ebase.Hosts = host
	n9eConfig.N9eBase = n9ebase

	dbMap := make(map[string]int)
	dbManualMap := make(map[string]int)
	// n9e branches
	for _, serviceBranchId := range strings.Split(setting.N9eSetting.N9eBranches, "|") {
		service := strings.Split(serviceBranchId, ":")[0]
		branchId, _ := strconv.Atoi(strings.Split(serviceBranchId, ":")[1])
		dbMap[service] = branchId
	}
	// n9e manual branches
	// logrus.Debug("setting.AppSetting.ManualNodes:", setting.N9eSetting.N9eManualBranches)
	for _, val := range strings.Split(setting.N9eSetting.N9eManualBranches, "|") {
		// logrus.Debug("val:", val)
		dbManualMap[val] = 0
	}

	n9eConfig.ServiceBranchMap = dbMap
	n9eConfig.ManualServiceBranchMap = dbManualMap

	// logrus.Debug("hosts:", n9e_config.Hosts)
	return n9eConfig, nil
}

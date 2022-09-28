package monitor

import (
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"strconv"
	"strings"
)

type N9e struct {
	Template          map[string]int
	ManualTemplate    map[string]int
	Token			  string
	Hosts             map[string]interface{}
	PrefixURL         string
	PostfixURL        string
	UpdateNodes       map[int]int
	DeleteNodes       []int
	URLSlice          []string
	Root              Node
	HostId            int
	MyConnStr 		  string
	InstanceMap		  map[int]string	 // pid    service_port
}

func (n9e *N9e)SetEnv(env string, ip string) error {

	n9e.PostfixURL = "/resources/bind"
	//n9e.PrefixURL = "https://n9e-cn.tigerbrokers.net/api/rdb/node/"
	n9e.Template = make(map[string]int)
	n9e.ManualTemplate = make(map[string]int)
	var tmpTemplate string

	if env == "gz" {

		n9e.PrefixURL = setting.GzSetting.URL
		n9e.Token = setting.GzSetting.TOKEN
		tmpTemplate = setting.GzSetting.Nodes
		n9e.Root.PATH = setting.GzSetting.PATH
		db_id, _ := strconv.Atoi(setting.GzSetting.DBID)
		n9e.Root.ID = db_id
		n9e.MyConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.GzSetting.User, setting.GzSetting.Pwd, setting.GzSetting.ConnString, setting.GzSetting.Port, setting.GzSetting.DB)
		//fmt.Println(setting.GzSetting.Pwd)
	} else if env == "us" {

		n9e.PrefixURL = setting.UsSetting.URL
		n9e.Token = setting.UsSetting.TOKEN
		tmpTemplate = setting.UsSetting.Nodes
		n9e.Root.PATH = setting.UsSetting.PATH
		db_id, _ := strconv.Atoi(setting.UsSetting.DBID)
		n9e.Root.ID = db_id
		n9e.MyConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.UsSetting.User, setting.UsSetting.Pwd, setting.UsSetting.ConnString, setting.UsSetting.Port, setting.UsSetting.DB)
	}
	// 手工维护的节点
	logging.Info("setting.AppSetting.ManualNodes:", setting.AppSetting.ManualNodes)
	for _, val  := range strings.Split(setting.AppSetting.ManualNodes, "|") {
		logging.Info("val:", val)
		n9e.ManualTemplate[val] = 0
	}
	//
	for _, val  := range strings.Split(tmpTemplate, "|") {
		service_slice := strings.Split(val, ":")
		port, _ := strconv.Atoi(service_slice[1])
		n9e.Template[service_slice[0]] = port
	}
	logging.Info("n9e.Template:", n9e.Template)
	logging.Info("n9e.PrefixURL: ", n9e.PrefixURL, "n9e.Token: ", n9e.Token)

	host := make(map[string]interface{})
	host["FIELD"] = "ident"
	host["ITEMS"] = []string{ip}
	n9e.Hosts = host
	logging.Info("hosts:", n9e.Hosts)

	return nil
}



func (n9e *N9e) Run(CmdType int) error {

	// 0 select
	// 1 update
	// 2 force
	// 3 clean

	// update server
	err := n9e.UpdateServerPort(CmdType)
	if err != nil {
		return err
	}

	// update n9e
	err = n9e.UpdateN9e(CmdType)
	if err != nil {
		return err
	}
	// update db
	err = n9e.UpdateDB()
	if err != nil {
		return err
	}

	return nil

}

package n9ev3

import (
	"bytes"
	"discovery/pkg/setting"
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
)


type Instances struct {

	n9ev3 *N9eV3
	HostId            int
	AllNodes       	  []int
	DelNodes          []int
	AddURLSlice          []string
}

func (i *Instances)Run(n9ev3 *N9eV3) error {

	fmt.Println("***************old mount list*********************")
	i.n9ev3 = n9ev3

	err := i.Query()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	logrus.Debug("real run")
	// query之后才能拿到hostId
	if i.n9ev3.N9econfig.Config.CmdType == "query" && i.HostId > 0 {
		logrus.Debug("query")
		return nil
	} else if (i.n9ev3.N9econfig.Config.CmdType == "delete" || i.n9ev3.N9econfig.Config.CmdType == "update_force") && i.HostId > 0 {
		// 删除老挂载
		logrus.Debug("delete")
		err = i.Clean()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
	} else if i.n9ev3.N9econfig.Config.CmdType == "update" || i.n9ev3.N9econfig.Config.CmdType == "update_force" {
		// 增加
		logrus.Debug("add")
		err = i.Add()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
	}

	fmt.Println("***************new mount list*********************")

	err = i.Query()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	return nil
}

type HostResult struct {

	Dat  HostDat   	   `json:"dat"`
	Err  interface{}   `json:"err"`
}

type HostDat struct {

	List  []Host  	`json:"list"`
	Total int    	`json:"total"`
}

type Host struct {

	ID 		int 		`json:"id"`
	UUID string 		`json:"uuid"`
	IDENT interface{} 	`json:"ident"`
	NAME interface{} 	`json:"name"`
	LABELS interface{} 	`json:"labels"`
	NOTE string 		`json:"note"`
	EXTEND string 		`json:"extend"`
	CATE string 		`json:"cate"`
	TENANT string 		`json:"tenant"`
	LAST_UPDATED string `json:"last_updated"`

}

type NodeResult struct {

	Dat []NodeDat 	    `json:"dat"`
	Err  interface{}    `json:"err"`
}

type NodeDat struct {

	ID     int    		`json:"id"`
	UUID   string 		`json:"uuid"`
	IDENT  interface{} 	`json:"ident"`
	NAME   interface{} 	`json:"name"`
	Nodes  []Node  	    `json:"nodes"`
}

type Node struct {

	ID          int   		 `json:id`
	PID         int   		 `json:pid`
	IDENT       interface{}  `json:"ident"`
	NAME        interface{}  `json:"name"`
	NOTE        interface{}  `json:"note"`
	PATH        string		 `json:"path""`
	Leaf        int          `json:"leaf"`
	Cate        string       `json:"cate"`
	IconColor   string       `json:"icon_color"`
	IconChar    string       `json:"icon_char"`
	Proxy       int          `json:"proxy"`
	Creator     string       `json:"creator"`
	LastUpdates string       `json:"last_updated"`
	Admins      string       `json:"admins"`
}

func (i *Instances)queryHostId() error {

	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := i.n9ev3.N9econfig.PrefixURL +  fmt.Sprintf("/api/rdb/node/1/resources?limit=100&p=1&query=%s", setting.AppSetting.IP)
	//logrus.Debug("full_url:", full_url)

	//var result Result
	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", i.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	defer resp.Body.Close()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	result := HostResult{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	// fmt.Println("result:", result)
	i.HostId = 0
	if result.Dat.Total > 0 {
		v := Host{}
		for _, v = range result.Dat.List {
			if v.IDENT == setting.AppSetting.IP {

				i.HostId = v.ID
				//logrus.Debug(fmt.Sprintf("n9e.HostId = %d", i.HostId))
			}
		}

		//logrus.Debug("q.HostId:", i.HostId)
	}

	return nil
}

func (i *Instances)Query() error {

	err := i.queryHostId()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	if i.HostId == 0 {
		// bug fix 20230314，如果这这个机器没有任何挂载就hostId=0；
		logrus.Info("node is not mount in n9ev3")
		return nil
	}
	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := i.n9ev3.N9econfig.PrefixURL +  fmt.Sprintf("/api/rdb/resources/bindings?ids=%d", i.HostId)
	//logrus.Debug("full_url:", full_url)

	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", i.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	defer resp.Body.Close()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	var result NodeResult
	//logrus.Debug("body:",string(body))
	err = json.Unmarshal(body, &result)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	// 需要增加没有注册上去的异常判断；
	nodes_slice := result.Dat[0].Nodes
	for _, db := range nodes_slice {
		// 打印当前的挂载点;
		// db.path: inner.other.other db.id: 150
		fmt.Println( "db.path:", db.PATH, "db.id:", db.ID)
		// db分支下才被管理。
		if strings.Split(db.PATH, ".")[1] == i.n9ev3.N9econfig.PATH {
			// 20220928 手工维护的分支
			//if strings.Split(db.PATH, ".")[2] != "backup" && strings.Split(db.PATH, ".")[2] != "mha" {
			db_second := strings.Split(db.PATH, ".")[2]
			i.AllNodes = append(i.AllNodes, db.ID)
			_, ok := i.n9ev3.N9econfig.ManualServiceBranchMap[db_second]
			// _, ok := q.ManualServiceBranchMap[db_second]
			if !ok {
				i.DelNodes = append(i.DelNodes, db.ID)
			}
		}

	}
	//logrus.Debug("AllNodes:", i.AllNodes)

	return nil
}

func (i *Instances)clean(node int) error {

	if i.HostId == 0 {
		logrus.Info("node is not mount in n9e v3")
		return nil
	}
	fmt.Println(fmt.Sprintf("delete node_id %d", node))
	// https://n9e-cn.tigerbrokers.netapi/rdb/node/2041/resources/unbind
	url := i.n9ev3.N9econfig.PrefixURL +  fmt.Sprintf("/api/rdb/node/%d/resources/unbind", node)

	host := make(map[string]interface{})

	host["ids"] = []int{i.HostId}

	bytesData, err := json.Marshal(host)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	reader := bytes.NewReader(bytesData)

	request, err := http.NewRequest("POST", url, reader)
	defer request.Body.Close()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", i.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	respBytes, err := ioutil.ReadAll(resp.Body)

	//if err != nil {
	//	fmt.Println(err.Error())
	logrus.Debug("respBytes: ", string((respBytes)))
	return nil

}

func (i *Instances)Clean() error {

	for _, node := range i.DelNodes {
		err := i.clean(node)
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
	}

	return nil
}

func (i *Instances)addOne(url string) error {


	//logrus.Debug("Hosts:", i.n9ev3.N9econfig.Hosts)
	//fmt.Println("add url:", url)
	bytesData, err := json.Marshal(i.n9ev3.N9econfig.Hosts)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	reader := bytes.NewReader(bytesData)

	request, err := http.NewRequest("POST", url, reader)
	defer request.Body.Close()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", i.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	respBytes, err := ioutil.ReadAll(resp.Body)

	//if err != nil 
	//	fmt.Println(err.Error())
	logrus.Debug("respBytes: ", string((respBytes)))
	return nil
}

func (i *Instances)addgetURLs() error {

	var full_url string
	//for db, _ := range add.UpdateNodes {
	for db, _ := range i.n9ev3.n9eBranchIdMap {
		full_url = i.n9ev3.N9econfig.PrefixURL + "/api/rdb/node/" + strconv.Itoa(db) + "/resources/bind"
		i.AddURLSlice = append(i.AddURLSlice, full_url)
	}
	return nil
}

func (i *Instances)Add() error {

	err := i.addgetURLs()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	//logrus.Debug("i.URLSlice:", i.AddURLSlice)

	for _, url := range i.AddURLSlice {

		logrus.Debug("url: ", url)
		err := i.addOne(url)
		if err != nil {
			logrus.Error(err.Error())
			return err
		}

	}
	return nil
}


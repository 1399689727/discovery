package n9ev3

import (
	"bytes"
	"discovery/env"
	"discovery/pkg/setting"
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	"io/ioutil"
	"net/http"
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


//type RootNode struct {
//	ID          int   		 `json:id`
//	PATH        string		 `json:"path""`
//}


type Query struct {
	N9eBase
	Root              env.RootNode
	ManualServiceBranchMap  map[string]int
	AllNodes       	  []int
	DelNodes          []int
}

type Clean struct {
	N9eBase
	DeleteNodes       []int
}

type Add struct {
	N9eBase
	UpdateNodes       map[int]int
	URLSlice          []string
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

func (q *Query)GetHostId() error {

	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := q.PrefixURL +  fmt.Sprintf("/api/rdb/node/1/resources?limit=100&p=1&query=%s", setting.AppSetting.IP)
	logrus.Debug("full_url:", full_url)

	//var result Result

	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", q.Token)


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
	q.HostId = 0
	if result.Dat.Total > 0 {
		v := Host{}
		for _, v = range result.Dat.List {
			if v.IDENT == setting.AppSetting.IP {

				q.HostId = v.ID
				logrus.Debug(fmt.Sprintf("n9e.HostId = %d", q.HostId))
			}
		}

		logrus.Debug("q.HostId:", q.HostId)
	}

	return nil
}

func (q *Query)Run() error {

	err := q.GetHostId()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	if q.HostId == 0 {
		 // bug 2023 0314，如果这这个机器没有任何挂载就hostId=0；
		logrus.Info("node is not mount in n9e v3")
		return nil
	}
	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := q.PrefixURL +  fmt.Sprintf("/api/rdb/resources/bindings?ids=%d", q.HostId)
	logrus.Debug("full_url:", full_url)

	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", q.Token)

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
	logrus.Debug("body:",string(body))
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
		if strings.Split(db.PATH, ".")[1] == q.Root.PATH {
			// 20220928 手工维护的分支
			//if strings.Split(db.PATH, ".")[2] != "backup" && strings.Split(db.PATH, ".")[2] != "mha" {
			db_second := strings.Split(db.PATH, ".")[2]
			q.AllNodes = append(q.AllNodes, db.ID)
			_, ok := q.ManualServiceBranchMap[db_second]
			if !ok {
				q.DelNodes = append(q.DelNodes, db.ID)
			}
		}

	}
	logrus.Debug("AllNodes:", q.AllNodes)

	return nil
}

func (cl *Clean)OneNode(node int) error {

	if cl.HostId == 0 {
		logrus.Info("node is not mount in n9e v3")
		return nil
	}
	fmt.Println(fmt.Sprintf("delete node_id %d", node))
	// https://n9e-cn.tigerbrokers.netapi/rdb/node/2041/resources/unbind
	url := cl.PrefixURL +  fmt.Sprintf("/api/rdb/node/%d/resources/unbind", node)

	host := make(map[string]interface{})

	host["ids"] = []int{cl.HostId}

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
	request.Header.Set("X-User-Token", cl.Token)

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

func (cl *Clean)Run() error {

	for _, node := range cl.DeleteNodes {
		err := cl.OneNode(node)
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
	}

	return nil
}

func (add *Add)oneNode(url string) error {


	logrus.Debug("Hosts:", add.Hosts)
	//fmt.Println("add url:", url)
	bytesData, err := json.Marshal(add.Hosts)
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
	request.Header.Set("X-User-Token", add.Token)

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

func (add *Add)getURLs() error {

	var full_url string
	for db, _ := range add.UpdateNodes {
		full_url = add.PrefixURL + "/api/rdb/node/" + strconv.Itoa(db) + add.PostfixURL
		add.URLSlice = append(add.URLSlice, full_url)
	}
	return nil
}

func (add *Add)Run() error {

	err := add.getURLs()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	logrus.Debug("add.URLSlice:", add.URLSlice)

	for _, url := range add.URLSlice {

		logrus.Debug("url: ", url)
		err := add.oneNode(url)
		if err != nil {
			logrus.Error(err.Error())
			return err
		}

	}
	return nil
}


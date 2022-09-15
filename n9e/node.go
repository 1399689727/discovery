package n9e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
)


type N9e struct {
	Template          map[string]int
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
	ServerMap     		    map[int]string	 // port    service
	InstanceMap				map[int]string	 // pid    service_port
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


func (n9e *N9e)SetEnv(env string, ip string) error {

	n9e.PostfixURL = "/resources/bind"
	//n9e.PrefixURL = "https://n9e-cn.tigerbrokers.net/api/rdb/node/"
	n9e.Template = make(map[string]int)
	var tmpTemplate string

	if env == "gz" {

		n9e.PrefixURL = setting.GzSetting.URL
		n9e.Token = setting.GzSetting.TOKEN
		tmpTemplate = setting.GzSetting.Nodes
		n9e.Root.PATH = setting.GzSetting.PATH
		db_id, _ := strconv.Atoi(setting.GzSetting.DBID)
		n9e.Root.ID = db_id
		n9e.MyConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.GzSetting.User, setting.GzSetting.Pwd, setting.GzSetting.ConnString, setting.GzSetting.Port, setting.GzSetting.DB)

	} else if env == "us" {

		n9e.PrefixURL = setting.UsSetting.URL
		n9e.Token = setting.UsSetting.TOKEN
		tmpTemplate = setting.UsSetting.Nodes
		n9e.Root.PATH = setting.UsSetting.PATH
		db_id, _ := strconv.Atoi(setting.UsSetting.DBID)
		n9e.Root.ID = db_id
		n9e.MyConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.UsSetting.User, setting.UsSetting.Pwd, setting.UsSetting.ConnString, setting.UsSetting.Port, setting.UsSetting.DB)
	}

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


func (n9e *N9e)TransferNodesToURL() error {

	var full_url string
	for db, _ := range n9e.UpdateNodes {
		full_url = n9e.PrefixURL + "/api/rdb/node/" + strconv.Itoa(db) + n9e.PostfixURL
		n9e.URLSlice = append(n9e.URLSlice, full_url)
	}
	return nil
}


func (n9e *N9e) GetNodes() error {

	n9e.getHostId()

	if n9e.HostId == 0 {
		logging.Info("node is new for n9e....")
		return nil
	}
	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := n9e.PrefixURL +  fmt.Sprintf("/api/rdb/resources/bindings?ids=%d", n9e.HostId)
	logging.Info("full_url:", full_url)


	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		logging.Error("******")
		logging.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", n9e.Token)


	client := http.Client{}
	resp, err := client.Do(request)
	defer resp.Body.Close()
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	var result NodeResult
	//fmt.Println("body:",string(body))
	err = json.Unmarshal(body, &result)
	if err != nil {
		logging.Error(err.Error())
		return err
	}

	nodes_slice := result.Dat[0].Nodes
	for _, db := range nodes_slice {
		logging.Info("db:", db)
		fmt.Println( "db.path:", db.PATH, "db.id:", db.ID)
		if strings.Split(db.PATH, ".")[1] == n9e.Root.PATH {
			n9e.DeleteNodes = append(n9e.DeleteNodes, db.ID)
		}

	}
	logging.Info(n9e.DeleteNodes)

	return nil
}


func (n9e *N9e) deleteNode(node int) error {

	if n9e.HostId == 0 {
		fmt.Println("node is not mount in n9e, do not delete")
		return nil
	}
	fmt.Println(fmt.Sprintf("delete node_id %d", node))
	// https://n9e-cn.tigerbrokers.netapi/rdb/node/2041/resources/unbind
	url := n9e.PrefixURL +  fmt.Sprintf("/api/rdb/node/%d/resources/unbind", node)

	host := make(map[string]interface{})

	host["ids"] = []int{n9e.HostId}
		//n9e.DeleteNodees

	bytesData, err := json.Marshal(host)
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	reader := bytes.NewReader(bytesData)

	request, err := http.NewRequest("POST", url, reader)
	defer request.Body.Close()
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", n9e.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	respBytes, err := ioutil.ReadAll(resp.Body)

	//if err != nil {
	//	fmt.Println(err.Error())
	logging.Info("respBytes: ", string((respBytes)))
	return nil

}


func (n9e *N9e) deleteNodes() error {

	for _, node := range n9e.DeleteNodes {
		err := n9e.deleteNode(node)
		if err != nil {
			logging.Error(err.Error())
			return err
		}
	}

	return nil
}


func (n9e *N9e) addNode(url string) error {


	logging.Info("Hosts:", n9e.Hosts)
	fmt.Println("add url:", url)
	bytesData, err := json.Marshal(n9e.Hosts)
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	reader := bytes.NewReader(bytesData)

	request, err := http.NewRequest("POST", url, reader)
	defer request.Body.Close()
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", n9e.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	respBytes, err := ioutil.ReadAll(resp.Body)

	//if err != nil 
	//	fmt.Println(err.Error())
	logging.Info("respBytes: ", string((respBytes)))
	return nil
}


func (n9e *N9e) addNodes() error {

	n9e.TransferNodesToURL()
	logging.Info("n9e.URLSlice:", n9e.URLSlice)

	for _, url := range n9e.URLSlice {

		logging.Info("url: ", url)
		err := n9e.addNode(url)
		if err != nil {
			logging.Error(err.Error())
			return err
		}

	}
	return nil
}


func (n9e *N9e) SetNodes(CmdType int) error {


	// 0 select
	// 1 update
	// 2 force
	// 3 clean

	fmt.Println("***************old mount list*********************")
	// 获取在挂的branch，并拿到删除列表；
	n9e.GetNodes()
	if ( CmdType == 2 || CmdType == 3 ) && n9e.HostId > 0 {
		// 删除老挂载
		n9e.deleteNodes()
	}


	if CmdType == 1 || CmdType == 2 {
		n9e.addNodes()
	}
	fmt.Println("***************new mount list*********************")
	n9e.GetNodes()
	return nil
}

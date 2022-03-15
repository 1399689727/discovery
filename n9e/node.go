package n9e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"io/ioutil"
	"strconv"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"strings"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"fmt"
)



type Server struct {
	Template          map[string]int
	Token			  string
	Hosts             map[string]interface{}
	PrefixURL         string
	PostfixURL        string
	UpdateNodes    	  []int
	DeleteNodes       []int
	URLSlice          []string
	node              Node
	Leafes            string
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

	ID int   		    `json:id`
	PID int   		    `json:pid`
	IDENT  interface{} 	`json:"ident"`
	NAME   interface{} 	`json:"name"`
	NOTE  interface{} 	`json:"note"`
	PATH string		    `json:"path""`
	Leaf int            `json:"leaf"`
	Cate string         `json:"cate"`
	IconColor string    `json:"icon_color"`
	IconChar string     `json:"icon_char"`
	Proxy int           `json:"proxy"`
	Creator string      `json:"creator"`
	LastUpdates string  `json:"last_updated"`
	Admins string       `json:"admins"`
}


func (server *Server)SetEnv(env string, ip string) error {

	server.PostfixURL = "/resources/bind"
	//server.PrefixURL = "https://n9e-cn.tigerbrokers.net/api/rdb/node/"
	server.Template = make(map[string]int)

	if env == "gz" {

		server.PrefixURL = setting.GzSetting.URL
		server.Token = setting.GzSetting.TOKEN
		server.Leafes = setting.GzSetting.BRANCHES
		server.node.PATH = setting.GzSetting.PATH
		db_id, _ := strconv.Atoi(setting.GzSetting.DBID)
		server.node.ID = db_id

	} else if env == "us" {

		server.PrefixURL = setting.UsSetting.URL
		server.Token = setting.UsSetting.TOKEN
		server.Leafes = setting.UsSetting.BRANCHES
		server.node.PATH = setting.UsSetting.PATH
		db_id, _ := strconv.Atoi(setting.UsSetting.DBID)
		server.node.ID = db_id
	}

	for _, val  := range strings.Split(server.Leafes, "|") {
		service_slice := strings.Split(val, ":")
		port, _ := strconv.Atoi(service_slice[1])
		server.Template[service_slice[0]] = port
	}
	logging.Info("server.Template:", server.Template)
	logging.Info("server.PrefixURL: ", server.PrefixURL, "server.Token: ", server.Token)

	host := make(map[string]interface{})
	host["FIELD"] = "ident"
	host["ITEMS"] = []string{ip}
	server.Hosts = host
	logging.Info("hosts:", server.Hosts)

	return nil
}


func (server *Server)TransferNodesToURL() error {

	var full_url string
	for _, db := range server.UpdateNodes {
		full_url = server.PrefixURL + "/api/rdb/node/" + strconv.Itoa(db) + server.PostfixURL
		server.URLSlice = append(server.URLSlice, full_url)
	}
	return nil
}



func (server *Server) GetNodes() error {

	if server.node.ID == 0 {
		logging.Info("node is new for n9e....")
		return nil
	}
	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := server.PrefixURL +  fmt.Sprintf("/api/rdb/resources/bindings?ids=%d", server.node.ID)
	logging.Info("full_url:", full_url)


	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		logging.Error("******")
		logging.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", server.Token)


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
	fmt.Println("**********************************************************")
	for _, db := range nodes_slice {
		logging.Info("db:", db)
		fmt.Println( "db.path:", db.PATH, "db.id:", db.ID)
		if strings.Split(db.PATH, ".")[1] == server.node.PATH {
			server.DeleteNodes = append(server.DeleteNodes,   db.ID)
		}

	}
	logging.Info(server.DeleteNodes)

	return nil
}


func (server *Server)CleanNodes() error {

	for _, node := range server.DeleteNodes {
		err := server.deleteNode(node)
		if err != nil {
			logging.Error(err.Error())
			return err
		}
	}

	return nil
}


func (server *Server)deleteNode(node int) error {

	if server.node.ID == 0 {
		fmt.Println("node is not mount in n9e, do not delete")
		return nil
	}
	fmt.Println(fmt.Sprintf("delete node_id %d", server.node.ID))
	// https://n9e-cn.tigerbrokers.netapi/rdb/node/2041/resources/unbind
	url := server.PrefixURL +  fmt.Sprintf("/api/rdb/node/%d/resources/unbind", node)

	host := make(map[string]interface{})

	host["ids"] = []int{server.node.ID}
		//server.DeleteNodees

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
	request.Header.Set("X-User-Token", server.Token)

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


func (server *Server)AddNodees() error {

	for _, url := range server.URLSlice {

		logging.Info("url: ", url)
		err := server.addNode(url)
		if err != nil {
			logging.Error(err.Error())
			return err
		}

	}
	return nil
}


func (server *Server)addNode(url string) error {


	logging.Info("Hosts:", server.Hosts)
	bytesData, err := json.Marshal(server.Hosts)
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
	request.Header.Set("X-User-Token", server.Token)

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

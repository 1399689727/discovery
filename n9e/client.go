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
	UpdateBranches    []int
	DeleteBranches    []int
	URLSlice          []string
	node              Branch
	Leafes          string
}


type LeafResult struct {

	Dat  LeafDat   `json:"dat"`
	Err  interface{}   `json:"err"`
}

type LeafDat struct {

	List  []Leaf  `json:"list"`
	Total int    `json:"total"`
}

type Leaf struct {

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

type BranchResult struct {

	Dat []BranchDat 	`json:"dat"`
	Err  interface{}    `json:"err"`
}



type BranchDat struct {

	ID     int    		`json:"id"`
	UUID   string 		`json:"uuid"`
	IDENT  interface{} 	`json:"ident"`
	NAME   interface{} 	`json:"name"`
	Nodes  []Branch  	`json:"nodes"`
}

// {"dat":[{"id":119,"uuid":"host-92","ident":"172.30.65.68","name":"GZ-VM-30-65-68",
// "nodes":[{"id":2350,"pid":2346,"ident":"haproxy","name":"haproxy","note":"","path":"inner.db.haproxy","leaf":1,"cate":"middleware","icon_color":"#3fe3ee","icon_char":"M","proxy":0,"creator":"sunlong","last_updated":"2022-03-14T14:22:12+08:00","admins":null},{"id":2351,"pid":2346,"ident":"mongo","name":"mongo","note":"","path":"inner.db.mongo","leaf":1,"cate":"middleware","icon_color":"#3fe3ee","icon_char":"M","proxy":0,"creator":"sunlong","last_updated":"2022-03-14T14:22:28+08:00","admins":null},{"id":2352,"pid":2346,"ident":"mysql","name":"mysql","note":"","path":"inner.db.mysql","leaf":1,"cate":"middleware","icon_color":"#3fe3ee","icon_char":"M","proxy":0,"creator":"sunlong","last_updated":"2022-03-14T14:22:41+08:00","admins":null},{"id":2353,"pid":2346,"ident":"redis","name":"redis","note":"","path":"inner.db.redis","leaf":1,"cate":"middleware","icon_color":"#3fe3ee","icon_char":"M","proxy":0,"creator":"sunlong","last_updated":"2022-03-14T14:22:50+08:00","admins":null}]}],"err":""}

type Branch struct {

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
	Proxy int        `json:"proxy"`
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


func (server *Server)TransferBranchesToURL() error {

	var full_url string
	for _, db := range server.UpdateBranches {
		full_url = server.PrefixURL + "/api/rdb/node/" + strconv.Itoa(db) + server.PostfixURL
		server.URLSlice = append(server.URLSlice, full_url)
	}
	return nil
}


func (server *Server)GetLeafId() error {

	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := server.PrefixURL +  fmt.Sprintf("/api/rdb/node/1/resources?limit=10&p=1&query=%s", setting.AppSetting.IP)
	logging.Info("full_url:", full_url)

	//var result Result

	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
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
	
	result := LeafResult{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	fmt.Println("result:", result)
	if result.Dat.Total == 0 {
		server.node.ID = 0
		logging.Info("add new node in n9e:", server.node.ID)
	} else {
		server.node.ID = result.Dat.List[0].ID
		logging.Info("server.id:", server.node.ID)
	}

	return nil
}


func (server *Server) GetBranches() error {

	if server.node.ID == 0 {
		fmt.Println("node is not mount in n9e")
		return nil
	}
	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := server.PrefixURL +  fmt.Sprintf("/api/rdb/resources/bindings?ids=%d", server.node.ID)
	logging.Info("full_url:", full_url)

	// {"dat":
	//
	// {"list":[{"id":1773,"uuid":"host-1778","ident":"172.30.65.37","name":"gz-vm-30-65-37","labels":"","note":"[db-devops]:gz-devops-172.30.65.241:3306(s)","extend":"{\"cpu\":\"8\",\"disk\":\"614Gi\",\"mem\":\"31Gi\"}","cate":"physical","tenant":"inner","last_updated":"2021-11-19T22:33:33+08:00"}] ,
	// "total":1},
	// "err":""}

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
	//fmt.Println(string(body))
	//var result map[string][]map[string][]Branch
	var result BranchResult
	// map[string]string
	fmt.Println("body:",string(body))
	err = json.Unmarshal(body, &result)
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	// nodes_slice := result["dat"][0]["nodes"]

	fmt.Println("result:", result)
	nodes_slice := result.Dat[0].Nodes
	// logging.Info("result:", result)
	fmt.Println("nodes_slice:", nodes_slice)
	fmt.Println("**********************************************************")
	for _, db := range nodes_slice {
		logging.Info("db:", db, "db.path:", db.PATH, "db_id:" ,db.ID)
		fmt.Println("db:", db, "db.path:", db.PATH, "db_id:" ,db.ID)
		if strings.Split(db.PATH, ".")[1] == server.node.PATH {
			server.DeleteBranches = append(server.DeleteBranches,   db.ID)
		}

	}
	logging.Info(server.DeleteBranches)

	return nil
}


func (server *Server)CleanBranches() error {

	for _, node := range server.DeleteBranches {
		err := server.deleteBranch(node)
		if err != nil {
			logging.Error(err.Error())
			return err
		}
	}

	return nil
}


func (server *Server)deleteBranch(node int) error {

	if server.node.ID == 0 {
		fmt.Println("node is not mount in n9e, do not delete")
		return nil
	}

	// https://n9e-cn.tigerbrokers.netapi/rdb/node/2041/resources/unbind
	url := server.PrefixURL +  fmt.Sprintf("/api/rdb/node/%d/resources/unbind", node)

	host := make(map[string]interface{})

	host["ids"] = []int{server.node.ID}
		//server.DeleteBranches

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


func (server *Server)AddBranches() error {

	for _, url := range server.URLSlice {

		logging.Info("url: ", url)
		err := server.addBranch(url)
		if err != nil {
			logging.Error(err.Error())
			return err
		}

	}
	return nil
}


func (server *Server)addBranch(url string) error {


	//{
	//	"field": "ident",
	//	"items": ["172.30.65.67", "172.30.65.68", "172.30.65.69"]
	//}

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

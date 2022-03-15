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
	node              Node
	Branches          string
}


type Result struct {

	Dat  DatStruct   `json:"dat"`
	Err  interface{}   `json:"err"`
}

type DatStruct struct {

	List  []Branch  `json:"list"`
	Total string    `json:"total"`
}

type Branch struct {

	ID 		int `json:"id"`
	UUID string `json:"uuid"`
	IDENT interface{} `json:"ident"`
	NAME interface{} `json:"name"`
	LABELS interface{} `json:"labels"`
	NOTE string `json:"note"`
	EXTEND string `json:"extend"`
	CATE string `json:"cate"`
	TENANT string `json:"tenant"`
	LAST_UPDATED string `json:"last_updated"`

}



// {"dat":
// {"list":[{"id":119,"uuid":"host-92","ident":"172.30.65.68","name":"GZ-VM-30-65-68","labels":"","note":"mysql-tdba-孙龙","extend":"{\"cpu\":\"2\",\"disk\":\"73Gi\",\"mem\":\"3Gi\"}","cate":"physical","tenant":"inner","last_updated":"2021-08-23T19:25:35+08:00"}],
// "total":1},
// "err":""}

//"id": 119,
//"uuid": "host-92",
//"ident": "172.30.65.68",
//"name": "GZ-VM-30-65-68",
//"labels": "",
//"note": "mysql-tdba-孙龙",
//"extend": "{\"cpu\":\"2\",\"disk\":\"73Gi\",\"mem\":\"3Gi\"}",
//"cate": "physical",
//"tenant": "inner",
//"last_updated": "2021-08-23T19:25:35+08:00"


type Node struct {
	ID int   		    `json:id`
	PATH string		    `json:string`
}

func (server *Server)SetEnv(env string, ip string) error {

	server.PostfixURL = "/resources/bind"
	//server.PrefixURL = "https://n9e-cn.tigerbrokers.net/api/rdb/node/"
	server.Template = make(map[string]int)

	if env == "gz" {

		server.PrefixURL = setting.GzSetting.URL
		server.Token = setting.GzSetting.TOKEN
		server.Branches = setting.GzSetting.BRANCHES
		server.node.PATH = setting.GzSetting.PATH
		db_id, _ := strconv.Atoi(setting.GzSetting.DBID)
		server.node.ID = db_id

	} else if env == "us" {

		server.PrefixURL = setting.UsSetting.URL
		server.Token = setting.UsSetting.TOKEN
		server.Branches = setting.UsSetting.BRANCHES
		server.node.PATH = setting.UsSetting.PATH
		db_id, _ := strconv.Atoi(setting.UsSetting.DBID)
		server.node.ID = db_id
	}

	for _, val  := range strings.Split(server.Branches, "|") {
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


func (server *Server)GetId() error {

	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := server.PrefixURL +  fmt.Sprintf("/api/rdb/node/1/resources?limit=10&p=1&query=%s", setting.AppSetting.IP)
	logging.Info("full_url:", full_url)

	//var result Result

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
	result := Result{}

	//logging.Info("body:", string(body))
	fmt.Println("body:", string(body))
	// body:

	// {"dat":
	// {"list":[{"id":119,"uuid":"host-92","ident":"172.30.65.68","name":"GZ-VM-30-65-68","labels":"","note":"mysql-tdba-孙龙","extend":"{\"cpu\":\"2\",\"disk\":\"73Gi\",\"mem\":\"3Gi\"}","cate":"physical","tenant":"inner","last_updated":"2021-08-23T19:25:35+08:00"}],
	// "total":1},
	// "err":""}

	err = json.Unmarshal(body, &result)
	if err != nil {
		logging.Error("******")
		logging.Error(err.Error())
		return err
	}
	//fmt.Println("body:", body)


	fmt.Println("result:", result)
	//if result.dat.total == 0 {
	//	server.node.ID = 0
	//	logging.Info("add new node in n9e:", server.node.ID)
	//} else {
	//	server.node.ID = result.dat.list[0].ID
	//	logging.Info("server.id:", server.node.ID)
	//}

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
	var result map[string][]map[string][]Node
	// map[string]string
	json.Unmarshal(body, &result)
	nodes_slice := result["dat"][0]["nodes"]
	// logging.Info("result:", result)
	//fmt.Println("nodes_slice:", nodes_slice)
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


func (server *Server)Clean() error {

	for _, node := range server.DeleteBranches {
		err := server.delete(node)
		if err != nil {
			logging.Error(err.Error())
			return err
		}
	}

	return nil
}


func (server *Server)delete(node int) error {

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


func (server *Server)AddHosts() error {

	for _, url := range server.URLSlice {

		logging.Info("url: ", url)
		err := server.addtHost(url)
		if err != nil {
			logging.Error(err.Error())
			return err
		}

	}
	return nil
}


func (server *Server)addtHost(url string) error {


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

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
	ID                int
}


type Node struct {
	ID int   		`json:id`
	PATH string		`json:string`
}

func (server *Server)SetEnv(env string, ip string) error {

	server.PostfixURL = "/resources/bind"
	//server.PrefixURL = "https://n9e-cn.tigerbrokers.net/api/rdb/node/"

	if env == "gz" {

		server.Template = make(map[string]int)
		server.PrefixURL = setting.GzSetting.URL
		server.Token = setting.GzSetting.TOKEN

		logging.Info("setting.GzSetting.BRANCHES:", setting.GzSetting.BRANCHES)

		for _, val  := range strings.Split(setting.GzSetting.BRANCHES, "|") {

			service_slice := strings.Split(val, ":")
			port, _ := strconv.Atoi(service_slice[1])
			server.Template[service_slice[0]] = port
		}
		logging.Info("server.Template:", server.Template)
		//server.Template = map[string]int{"cdc": 2043, "dm-master": 2043, "dm-worker": 2043, "pd-server": 2043, "tidb-server": 2043, "tikv-server": 2043,
		//	"codis-dashboard": 2040, "codis-fe": 2040, "codis-proxy": 2040, "codis-server": 2040,
		//	"redis-server": 2039, "redis-sentinel": 2039,
		//	"mongod": 2041,
		//	"canal": 2223,
		//	"zookeeper": 2322,
		//	"mysqld": 2042,
		//	"haproxy": 2326,
		//}
		logging.Info("server.PrefixURL: ", server.PrefixURL, "server.Token: ", server.Token)
		//fmt.Println(setting.AppSetting.Netstat)
		host := make(map[string]interface{})

		host["FIELD"] = "ident"
		host["ITEMS"] = []string{ip}
		server.Hosts = host
		logging.Info("hosts:", server.Hosts)
	} else if env == "us" {

	}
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

	var result map[string]map[string][]map[string]int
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
	json.Unmarshal(body, &result)
	server.ID = result["dat"]["list"][0]["id"]
	logging.Info("server.id:", server.ID)
	return nil
}

func (server *Server) GetBranches() error {


	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := server.PrefixURL +  fmt.Sprintf("/api/rdb/resources/bindings?ids=%d", server.ID)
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
	//json.Unmarshal(body, &result)
	//server.ID = result["dat"]["list"][0]["id"]
	//logging.Info("server.id:", server.ID)
	var result map[string][]map[string][]Node
	// map[string]string
	json.Unmarshal(body, &result)
	nodes_slice := result["dat"][0]["nodes"]
	fmt.Println("result:", result)

	for _, db := range nodes_slice {
		fmt.Println("db:", db, "db.path:", db.PATH, "db_id:" ,db.ID)
		if strings.Split(db.PATH, ".")[1] == setting.AppSetting.PATH {
			server.DeleteBranches = append(server.DeleteBranches,   db.ID)
		}

	}
	fmt.Println(server.DeleteBranches)
	fmt.Println()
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

	// https://n9e-cn.tigerbrokers.netapi/rdb/node/2041/resources/unbind
	url := server.PrefixURL +  fmt.Sprintf("/api/rdb/node/%d/resources/unbind", node)

	host := make(map[string]interface{})

	host["ids"] = []int{server.ID}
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

package n9e

import (
	"fmt"
	"bytes"
	"encoding/json"
	"net/http"
	"io/ioutil"
	"strconv"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"strings"
)



type Server struct {
	Template          map[string]int
	Token			  string
	Hosts             map[string]interface{}
	PrefixURL         string
	PostfixURL        string
	UpdateBranches       []int
	URLSlice          []string
}


func (server *Server)SetEnv(env string, ip string) error {

	server.PostfixURL = "/resources/bind"
	//server.PrefixURL = "https://n9e-cn.tigerbrokers.net/api/rdb/node/"

	if env == "gz" {

		server.Template = make(map[string]int)
		server.PrefixURL = setting.GzSetting.URL
		server.Token = setting.GzSetting.TOKEN

		fmt.Println("setting.GzSetting.BRANCHES:", setting.GzSetting.BRANCHES)

		for _, val  := range strings.Split(setting.GzSetting.BRANCHES, "|") {

			service_slice := strings.Split(val, ":")
			port, _ := strconv.Atoi(service_slice[1])
			server.Template[service_slice[0]] = port
		}

		//server.Template = map[string]int{"cdc": 2043, "dm-master": 2043, "dm-worker": 2043, "pd-server": 2043, "tidb-server": 2043, "tikv-server": 2043,
		//	"codis-dashboard": 2040, "codis-fe": 2040, "codis-proxy": 2040, "codis-server": 2040,
		//	"redis-server": 2039, "redis-sentinel": 2039,
		//	"mongod": 2041,
		//	"canal": 2223,
		//	"zookeeper": 2322,
		//	"mysqld": 2042,
		//	"haproxy": 2326,
		//}
		//server.Token = "acdbc1a1e4ac98f9ec21ba67f96079b5"
		fmt.Println("server.PrefixURL: ", server.PrefixURL, "server.Token: ", server.Token)
		//fmt.Println(setting.AppSetting.Netstat)
		host := make(map[string]interface{})

		host["FIELD"] = "ident"
		host["ITEMS"] = []string{ip}
		server.Hosts = host
		fmt.Println("hosts:", server.Hosts)
	} else if env == "us" {

	}
	return nil
}


func (server *Server)TransferBranchesToURL() error {

	var full_url string
	for _, db := range server.UpdateBranches {
		full_url = server.PrefixURL + strconv.Itoa(db) + server.PostfixURL
		server.URLSlice = append(server.URLSlice, full_url)
	}
	return nil
}




func (server *Server)PostHosts() error {

	for _, url := range server.URLSlice {

		fmt.Println("url: ", url)
		err := server.postHost(url)
		if err != nil {
			fmt.Println(err.Error())
			return err
		}

	}
	return nil
}


func (server *Server)postHost (url string) error {

	//var n9e_url string
	//
	//n9e_url = "https://n9e-cn.tigerbrokers.net/api/rdb/node/2323/resources/bind"

	//fmt.Println(n9e_url)

	//host := Host{
	//	FIELD: "ident",
	//	ITEMS: []string{"172.30.65.68", "172.30.65.67"},
	//}

	fmt.Println("Hosts:", server.Hosts)
	bytesData, err := json.Marshal(server.Hosts)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	reader := bytes.NewReader(bytesData)

	request, err := http.NewRequest("POST", url, reader)
	defer request.Body.Close()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", server.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fmt.Println("Body:", resp.Body, "Status:",  resp.Status, resp.StatusCode)
	respBytes, err := ioutil.ReadAll(resp.Body)

	//if err != nil {
	//	fmt.Println(err.Error())
	//}
	fmt.Println("respBytes: ", string((respBytes)))
	return nil
}

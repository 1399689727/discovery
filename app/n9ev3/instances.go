package n9ev3

import (
	"bytes"
	"discovery/pkg/logger"
	"discovery/pkg/setting"
	"encoding/json"
	"fmt"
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
	AddURLSlice       []string
}

func NewInstance(n9ev3 *N9eV3) (*Instances, error) {
	i := &Instances{}
	// 服务转化成n9e对应的分支
	i.n9ev3 = n9ev3
	if err := i.Service2Branches(); err != nil {
		return nil, err
	}
	if err := i.queryHostId(); err != nil {
		return nil, err
	}
	return i, nil
}

func (i *Instances)Service2Branches() error {

	// 生成需要插入的n9e branch的记录
	// var branch int
	//logger.Info("ana.NetstatServiceMap:", ana.NetstatServiceMap)
	// 生成待更新的分支
	// 20230316，修复注册到n9e v3失败;
	// INFO[0000] ana.PidServicePortMap:map[21373:::mysqld:[3306] 2735:::redis-server:[6379] 2788:::redis-sentinel:[11000] 8907:::mongod:[27017]]

	ServiceMap := map[string]int{}
	for pid_service, _ := range i.n9ev3.PidServicePortMap {
		ServiceMap[strings.Split(pid_service, ":::")[1]] = 0
	}
	// ServiceMap: map[13762:0 19679:0 28519:0 29059:0 3679:0]
	fmt.Println("ServiceMap:", ServiceMap)
	// ServiceMap: map[mongod:0 mysqld:0 redis-sentinel:0 redis-server:0]
	currService := make(map[int]int)
	for service, _ := range ServiceMap {
		branch, ok := i.n9ev3.N9econfig.ServiceBranchMap[service]
		if ok && branch > 0 {
			//logger.Debug("branch:", branch)
			currService[branch] = 0
		}
	}
	i.n9ev3.n9eBranchIdMap = currService
	return nil

}

func (i *Instances)Query() error {

	if i.HostId == 0 {
		// bug fix 20230314，如果这这个机器没有任何挂载就hostId=0；
		logger.Warn("no service mount on n9ev3")
		return nil
	}
	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := i.n9ev3.N9econfig.PrefixURL +  fmt.Sprintf("/api/rdb/resources/bindings?ids=%d", i.HostId)
	//logger.Debug("full_url:", full_url)

	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", i.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	defer resp.Body.Close()
	if err != nil {
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var result NodeResult
	//logger.Debug("body:",string(body))
	err = json.Unmarshal(body, &result)
	if err != nil {
		return err
	}

	// 需要增加没有注册上去的异常判断；
	nodes_slice := result.Dat[0].Nodes
	for _, db := range nodes_slice {
		// 打印当前的挂载点;
		// db.path: inner.other.other db.id: 150
		// fmt.Println( "db.path:", db.PATH, "db.id:", db.ID)
		fmt.Printf("db.path: %-30s db.id: %-5d \n", db.PATH, db.ID)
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
	//logger.Debug("AllNodes:", i.AllNodes)

	return nil
}

func (i *Instances)Update() error {

	fmt.Println("---------------old mount list---------------")
	if err := i.Query(); err != nil {
		return err
	}
	if err := i.update(); err != nil {
		return err
	}
	fmt.Println("---------------new mount list---------------")

	if err := i.Query(); err != nil {
		return err
	}
	return nil
}

func (i *Instances)Delete() error {

	fmt.Println("---------------old mount list---------------")
	if err := i.Query(); err != nil {
		return err
	}

	if err := i.clean(); err != nil {
		return err
	}
	fmt.Println("---------------new mount list---------------")

	if err := i.Query(); err != nil {
		return err
	}
	return nil
}

func (i *Instances)UpdateForce() error {

	fmt.Println("---------------old mount list---------------")
	if err := i.Query(); err != nil {
		return err
	}

	if err := i.clean(); err != nil {
		return err
	}
	if err := i.update(); err != nil {
		return err
	}
	fmt.Println("---------------new mount list---------------")
	if err := i.Query(); err != nil {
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
	//logger.Debug("full_url:", full_url)

	//var result Result
	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {

		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", i.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	defer resp.Body.Close()
	if err != nil {

		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {

		return err
	}

	result := HostResult{}
	err = json.Unmarshal(body, &result)
	if err != nil {

		return err
	}
	// fmt.Println("result:", result)
	i.HostId = 0
	if result.Dat.Total > 0 {
		v := Host{}
		for _, v = range result.Dat.List {
			if v.IDENT == setting.AppSetting.IP {

				i.HostId = v.ID
				//logger.Debug(fmt.Sprintf("n9e.HostId = %d", i.HostId))
			}
		}

		//logger.Debug("q.HostId:", i.HostId)
	}

	return nil
}

func (i *Instances)cleanOne(node int) error {

	if i.HostId == 0 {
		logger.Info("node is not mount in n9e v3")
		return nil
	}
	fmt.Println(fmt.Sprintf("delete node_id %d", node))
	// https://n9e-cn.tigerbrokers.netapi/rdb/node/2041/resources/unbind
	url := i.n9ev3.N9econfig.PrefixURL +  fmt.Sprintf("/api/rdb/node/%d/resources/unbind", node)

	host := make(map[string]interface{})

	host["ids"] = []int{i.HostId}

	bytesData, err := json.Marshal(host)
	if err != nil {
		return err
	}
	reader := bytes.NewReader(bytesData)

	request, err := http.NewRequest("POST", url, reader)
	defer request.Body.Close()
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", i.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	respBytes, err := ioutil.ReadAll(resp.Body)

	//if err != nil {
	//	fmt.Println(err.Error())
	logger.Debug("respBytes: ", string((respBytes)))
	return nil

}

func (i *Instances)clean() error {

	if i.HostId == 0 {
		// bug fix 20230314，如果这这个机器没有任何挂载就hostId=0；
		logger.Warn("no service mount on n9ev3")
		return nil
	}
	for _, node := range i.DelNodes {
		err := i.cleanOne(node)
		if err != nil {
			return err
		}
	}

	return nil
}

func (i *Instances)addOne(url string) error {


	//logger.Debug("Hosts:", i.n9ev3.N9econfig.Hosts)
	//fmt.Println("add url:", url)
	bytesData, err := json.Marshal(i.n9ev3.N9econfig.Hosts)
	if err != nil {
		return err
	}
	reader := bytes.NewReader(bytesData)

	request, err := http.NewRequest("POST", url, reader)
	defer request.Body.Close()
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", i.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	respBytes, err := ioutil.ReadAll(resp.Body)

	//if err != nil 
	//	fmt.Println(err.Error())
	logger.Debug("respBytes: ", string((respBytes)))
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

func (i *Instances)update() error {

	if i.HostId == 0 {
		// bug fix 20230314，如果这这个机器没有任何挂载就hostId=0；
		logger.Warn("no service mount on n9ev3")
		return nil
	}
	err := i.addgetURLs()
	if err != nil {
		return err
	}
	//logger.Debug("i.URLSlice:", i.AddURLSlice)

	for _, url := range i.AddURLSlice {

		logger.Debug("url: ", url)
		err := i.addOne(url)
		if err != nil {
			return err
		}

	}
	return nil
}

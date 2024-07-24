package prom

import (
	"bytes"
	"discovery/pkg"
	"discovery/pkg/logger"
	"discovery/pkg/setting"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

type requestData struct {
	IP    string         `json:"ip"`
	ETCD  string         `json:"etcd"`
	Ports map[int]string `json:"ports"`
}

type ResponseData struct {
	Data   	  map[int]PortTag       `json:"data"`
	Code  	  int    				`json:"code"`
	IsSuccess bool   				`json:"is_success"`
	Message   string 				`json:"message"`
}

type IP struct {
	Hostname string `json:"hostname"`
	Zone  	 string `json:"zone"`
	Cabinet  string `json:"cabinet"`
	Env  	 string `json:"env"`
	BU  	 string `json:"bu"`
}

type PortTag struct {
	Cluster  	 string `json:"cluster"`
	BusinessUnit string `json:"bu"`
	Important    int    `json:"important"`
}

type Sink2Disk struct {
	fname 					 string
	data				     map[int]PortTag
	IncPidServicePortMap	 map[string]int
}

func GetTagFromDBA(pro *Prom) (fileMap map[int]PortTag, err error){

	s := &Sink2Disk{}
	s.fname = setting.AppSetting.PidServiceTagFile
	s.IncPidServicePortMap = pro.IncPidServicePortMap
	// etcdctl --endpoints=172.30.65.37:2379 get /db/v1/172.30.65.37
	if len(setting.AppSetting.DBAURL) > 0 && len(setting.AppSetting.DBATOKEN) > 0 {

		err = s.writeTag()
		if err != nil {
			logger.Error("access DBA interface error")
			return map[int]PortTag{}, err
		} else {
			logger.Info("access metdata via DBA interface")
		}

	} else {
		logger.Warn("access metadata via local file")
	}

	err = s.read()
	if err != nil {
		logger.Error("read tags file error")
		return map[int]PortTag{}, err
	}
	return s.data, nil
}

func (s *Sink2Disk)writeTag() (err error){

	// 组装request数据
	r := requestData{}
	r.IP = setting.AppSetting.IP
	r.ETCD = setting.ProSetting.EtcdLocation
	ports := make(map[int]string)
	for pid_service, port := range s.IncPidServicePortMap {
		ports[port] = pid_service
	}
	r.Ports = ports
	//fmt.Println(r)
	// 将Person对象转换为JSON
	jsonData, err := json.Marshal(r)
	if err != nil {
		logger.Error("Error marshaling to JSON:", err)
		return
	}

	// 接口调用
	full_url := fmt.Sprintf("%s/api/v1/public/discovery/", setting.AppSetting.DBAURL)
	logger.Debug("jsonData:",string(jsonData), "full_url:", full_url)
	request, err := http.NewRequest("POST", full_url, bytes.NewBuffer(jsonData))
	if err != nil {
		logger.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", fmt.Sprintf("Token %s", setting.AppSetting.DBATOKEN))
	client := http.Client{}

	// 获取response数据
	resp, err := client.Do(request)
	defer resp.Body.Close()
	if err != nil {
		logger.Error(err.Error())
		return
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logger.Error(err.Error())
		return
	}

	var responseData ResponseData
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		logger.Error(string(body))
		logger.Error(err.Error())
		return
	}

	s.data = responseData.Data

	//fmt.Println("-------------------unique service tag-------------------")
	//for port, tag := range s.data {
	//	fmt.Println(fmt.Sprintf("%-5d", port), tag)
	//}
	if responseData.Code != 200 {
		return errors.New(responseData.Message)
	}

	err = s.write()
	if err != nil {
		logger.Error("write tags file error")
		return
	}

	return
}

func (s *Sink2Disk)write() (err error) {

	// 将 JSON 数据写入文件
	f, err := os.OpenFile(s.fname, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return
	}
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", " ")
	// 将 map 编码为 JSON 并写入文件
	err = encoder.Encode(s.data)
	if err != nil {
		return
	}
	logger.Debug(fmt.Sprintf("write %s succeed", s.fname))
	return nil
}

func (s *Sink2Disk)read() (err error) {

	// 如果文件不存在，返回空
	if !pkg.FileExists(s.fname) {
		s.data = map[int]PortTag{}
		return nil
	}

	jsonData, err := ioutil.ReadFile(s.fname)
	if err != nil {
		logger.Error(err.Error())
		return
	}
	// 处理文件为空
	if len(jsonData) == 0 {
		s.data = map[int]PortTag{}
		return nil
	}
	err = json.Unmarshal(jsonData, &s.data)
	if err != nil {
		logger.Error("jsonData:", jsonData)
		logger.Error(err.Error())
		return
	}
	logger.Debug(fmt.Sprintf("read %s succeed", s.fname))
	return  nil
}

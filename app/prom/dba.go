package prom

import (
	"bytes"
	"discovery/pkg/logger"
	"discovery/pkg/setting"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)


type DBAPlatform struct {
	DBAURL 	 string
	DBATOKEN string
	inData   requestData
	OutData  map[int]PortTag
}

// Discovery({"ip": "10.68.37.153", "etcd": "gz","ports": {"9200":  "8975:::mysqld"}}).register()
// Discovery({"ip": "172.28.48.25", "etcd": "gz"}).de_register()

type EtcdData struct {
	IP    string         `json:"ip"`
	ETCD  string         `json:"etcd"`
}

type requestData struct {
	EtcdData
	Ports map[int]string `json:"ports"`
}

type ResponseDeEtcdData struct {
	Data   	  string       			`json:"data"`
	Code  	  int    				`json:"code"`
	IsSuccess bool   				`json:"is_success"`
	Message   string 				`json:"message"`
}

type ResponseData struct {
	Data   	  map[int]PortTag       `json:"data"`
	Code  	  int    				`json:"code"`
	IsSuccess bool   				`json:"is_success"`
	Message   string 				`json:"message"`
}

func NewDBAPlatform(IncPidServicePortMap map[string]int) *DBAPlatform {

	if len(setting.AppSetting.DBAURL) == 0 || len(setting.AppSetting.DBATOKEN) == 0 {
		logger.Error("DBAURL or DBATOKEN is empty in config file")
		return nil
	}
	inData := requestData{}
	inData.IP = setting.AppSetting.IP
	inData.ETCD = setting.ProSetting.EtcdLocation

	ports := make(map[int]string)
	for pid_service, port := range IncPidServicePortMap {
		ports[port] = pid_service
	}
	inData.Ports = ports

	return &DBAPlatform{
		DBAURL:   setting.AppSetting.DBAURL,
		DBATOKEN: setting.AppSetting.DBATOKEN,
		inData:   inData,
	}
}

func (dba *DBAPlatform)DeRegister() (err error){

	// 将Person对象转换为JSON
	jsonData, err := json.Marshal(dba.inData)
	if err != nil {
		logger.Error("Error marshaling to JSON:", err)
		return
	}
	// 接口调用
	url := fmt.Sprintf("%s/api/v1/public/deregister_discovery/", dba.DBAURL)
	logger.Debug("jsonData:",string(jsonData), "url:", url)
	request, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", fmt.Sprintf("Token %s", dba.DBATOKEN))
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	// 获取response数据
	resp, err := client.Do(request)
	defer func() {
		// 如果你在使用 http.Request 时遇到此错误，可能是请求或响应对象为 nil。确保在使用之前检查它们是否为 nil。
		if resp != nil {
			if err := resp.Body.Close(); err != nil {
				logger.Error("resp.Body.Close() error:", err.Error())
			}
		}
	}()
	if err != nil {
		logger.Error("client.Do(request) error:", err.Error())
		return
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {

		return
	}

	var responseData ResponseDeEtcdData
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		logger.Error(string(body))
		logger.Error(err.Error())
		return
	}

	if responseData.Code != 200 {
		logger.Error(fmt.Sprintf("responseData.Code = %d responseData.Message = %s",responseData.Code, responseData.Message))
		return errors.New("DeRegister failed")
	} else {
		logger.Info("DeRegister success")
		return  nil
	}
}

func (dba *DBAPlatform)Register() (err error){

	// 将Person对象转换为JSON
	jsonData, err := json.Marshal(dba.inData)
	if err != nil {
		logger.Error("Error marshaling to JSON:", err)
		return
	}

	// 接口调用
	url := fmt.Sprintf("%s/api/v1/public/discovery/", dba.DBAURL)
	logger.Debug("jsonData:",string(jsonData), "url:", url)
	request, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", fmt.Sprintf("Token %s", dba.DBATOKEN))
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	// 获取response数据
	resp, err := client.Do(request)
	defer func() {
		// 如果你在使用 http.Request 时遇到此错误，可能是请求或响应对象为 nil。确保在使用之前检查它们是否为 nil。
		if resp != nil {
			if err := resp.Body.Close(); err != nil {
				logger.Error("resp.Body.Close() error:", err.Error())
			}
		}
	}()
	if err != nil {
		logger.Error("client.Do(request) error:", err.Error())
		return
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {

		return
	}

	var responseData ResponseData
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		logger.Error(string(body))
		logger.Error(err.Error())
		return
	}
	dba.OutData = responseData.Data
	if responseData.Code != 200 {
		logger.Error(fmt.Sprintf("responseData.Code = %d responseData.Message = %s",responseData.Code, responseData.Message))
		return errors.New("Register failed")
	} else {
		logger.Info("Register success")
		return  nil
	}

}
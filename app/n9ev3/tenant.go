package n9ev3

import (
	"bytes"
	"discovery/pkg/setting"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/sirupsen/logrus"
	"io/ioutil"
	"net/http"
)


type Tenant struct {
	n9ev3 			  *N9eV3
	ID                int64
	IsTenant          bool
}

type TenentResult struct {

	Dat  []Tenent   `json:"dat"`
	Err  interface{}   `json:"err"`
}

type Tenent struct {
	Id     int64  `json:"id"`
	SN     string `json:"sn" xorm:"'sn'"`
	IP     string `json:"ip" xorm:"'ip'"`
	Ident  string `json:"ident"`
	Name   string `json:"name"`
	Note   string `json:"note"`
	CPU    string `json:"cpu" xorm:"'cpu'"`
	Mem    string `json:"mem"`
	Disk   string `json:"disk"`
	Cate   string `json:"cate"`
	Clock  int64  `json:"clock"`
	Tenant string `json:"tenant"`
}

// n9e v3 tenant 注册
func (te *Tenant)Run(n9ev3 *N9eV3) error {

	te.n9ev3 = n9ev3
	err := te.GetStatus()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	logrus.Info(fmt.Sprintf("before IsTenant = %t", te.IsTenant))
	if te.IsTenant == false {

		err = te.Update()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
		err = te.GetStatus()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
		logrus.Info(fmt.Sprintf("After IsTenant = %t", te.IsTenant))
		if te.IsTenant == false {
			logrus.Error("not tenant")
			return errors.New("not tenant")
		}
		return nil
	}
	return nil

}

func (te *Tenant)GetStatus() error {

	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := te.n9ev3.N9econfig.PrefixURL +  fmt.Sprintf("/api/ams-ce/hosts/search?batch=%s&field=ident&limit=10&p=1", setting.AppSetting.IP)
	logrus.Debug("full_url:", full_url)

	//var result Result

	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", te.n9ev3.N9econfig.Token)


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

	result := TenentResult{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	fmt.Println("result:", result)

	te.ID = result.Dat[0].Id
	if result.Dat[0].Tenant == "inner" {
		te.IsTenant = true
	} else {
		te.IsTenant = false
	}
	return nil
}

func (te *Tenant)Update() error {


	fmt.Println("UpdateTenant")
	// Request URL: https://n9e-cn.tigerbrokers.net/api/ams-ce/hosts/tenant
	// https://n9e-cn.tigerbrokers.netapi/rdb/node/2041/resources/unbind
	url := te.n9ev3.N9econfig.PrefixURL +  fmt.Sprintf("/api/ams-ce/hosts/tenant")
	host := make(map[string]interface{})
	// {tenant: "inner", ids: [4262]}
	host["tenant"] = "inner"
	host["ids"] = []int64{te.ID}
	//n9e.DeleteNodees
	fmt.Println(host)
	bytesData, err := json.Marshal(host)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	reader := bytes.NewReader(bytesData)

	request, err := http.NewRequest("PUT", url, reader)
	defer request.Body.Close()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", te.n9ev3.N9econfig.Token)

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	respBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	logrus.Info("respBytes: ", string((respBytes)))
	return nil
}
package prom

import (
	"bytes"
	"discovery/app/anaylze"
	"discovery/app/load"
	"discovery/pkg"
	"discovery/pkg/logger"
	"discovery/pkg/message"
	"discovery/pkg/setting"
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/template"
)

type Prom struct {

	IncPidServicePortMap	 map[string]int        // 出参：增量map
	fileMap 				 map[int]PortTag
	promconfig               *load.PromConfig
	Templ 					 string
	TelegrafConfig
}

func (pro *Prom)incTags() (err error) {

	data, err := GetTagFromDBA(pro)
	if err != nil {
		logger.Error(err.Error())
		return
	}
	pro.fileMap = data

	MiddleWares  :=  []MiddleWare{}
	for pid_service, port := range pro.IncPidServicePortMap {
		m := MiddleWare{}
		service := strings.Split(pid_service, ":::")[1]
		switch service {
		//case "mysqld":
		//	m.Host =  "127.0.0.1"
		default:
			m.Host =  setting.AppSetting.IP
		}
		m.Port = port
		m.DBCategory = service

		if val, ok := pro.fileMap[port]; ok{
			m.BusinessUnit = val.BusinessUnit
			m.Cluster = val.Cluster
			m.Important = strconv.Itoa(val.Important)
		} else {
			m.BusinessUnit = "unknown"
			m.Cluster = "unknown"
			m.Important = "99"
		}

		MiddleWares = append(MiddleWares, m)
	}

	pro.MiddleWares = MiddleWares
	return
}

func (pro *Prom)print() (err error) {

	var keys []int
	printPortServiceMap := make(map[int]string)
	for _, k := range pro.MiddleWares {
		printPortServiceMap[k.Port] = fmt.Sprintf("%s:::%s", k.DBCategory, k.Cluster)
		keys = append(keys, k.Port)
	}

	sort.Ints(keys)
	keys = pkg.RemoveDuplicates(keys)
	fmt.Println("---------------incremental service tag---------------")
	for _, k := range keys {
		fmt.Printf("%-5d %-30s \n", k, printPortServiceMap[k])
	}
	fmt.Println("----------------------------------------------------")
	return
}

func (pro *Prom)Delete() (err error) {

	logger.Info("delete file ", setting.ProSetting.PromeTelegrafConf)
	err = os.RemoveAll(setting.ProSetting.PromeTelegrafConf)
	if os.IsNotExist(err) {
		//
	} else if err != nil {
		return err
	}
	return pro.restartTelegraf()
}

func (prom *Prom)statusTelegraf() (err error) {

	var stdout, stderr bytes.Buffer

	// status telegraf
	cmd := exec.Command("bash", "-c", "systemctl status telegraf")

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	outStr, errStr := string(stdout.Bytes()), string(stderr.Bytes())
	logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))

	if err != nil || errStr != "" {
		return errors.New("systemctl status telegraf failed")
	} else {
		logger.Info("systemctl status telegraf ok")
		return nil
	}
}

func (pro *Prom)restartTelegraf() (err error) {

	// restart telegraf
	cmd := exec.Command("bash", "-c", "systemctl restart telegraf")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	outStr, errStr := string(stdout.Bytes()), string(stderr.Bytes())
	logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))

	if err != nil || errStr != "" {
		logger.Error("systemctl restart telegraf failed")
		return err
	} else {
		logger.Info("systemctl restart telegraf ok")
	}

	return pro.statusTelegraf()
}

func (pro *Prom)Update() (err error) {

	if err = pro.incTags(); err != nil {
		return
	}
	if err = pro.print(); err != nil {
		return
	}
	if err = pro.GetServices(); err != nil {
		return
	}
	if err = pro.genTemplate(); err != nil {
		return
	}

	// 创建模板
	t, err := template.New("telegrafConfig").Funcs(template.FuncMap{
		"join": func(elements []string, sep string) string {
			return fmt.Sprintf("%s", sep, elements)
		},
	}).Parse(pro.Templ)
	if err != nil {
		fmt.Println("parse config file error:", err)
		return
	}

	telegrafConfig := pro.TelegrafConfig
	// 如果目录不存在就创建目录
	dirname_ := filepath.Dir(setting.ProSetting.PromeTelegrafConf)
	if _, err := os.Stat(dirname_); os.IsNotExist(err) {
		err := os.MkdirAll(dirname_, os.ModePerm)
		if err != nil {
			logger.Error("Error creating directory:", err)
		} else {
			fmt.Println("Directory created successfully")
		}
	}
	// 创建配置文件
	file, err := os.OpenFile(setting.ProSetting.PromeTelegrafConf, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		logger.Error(err.Error())
		return
	}
	logger.Info("generate telegraf:", setting.ProSetting.PromeTelegrafConf)
	// 生成Telegraf配置文件
	err = t.Execute(file, telegrafConfig)
	if err != nil {
		logger.Error("telegrafConfig:", err)
		return
	}
	err = pro.restartTelegraf()
	return
}

func (pro *Prom)Read() (err error) {

	return nil
}

func (pro *Prom)UpdateForce() (err error) {

	err = pro.Delete()
	if err != nil {
		return err
	}
	return pro.Update()
}

func (pro *Prom)Run(ana *anaylze.Analyze, promc *load.PromConfig) (err error) {

	pro.promconfig = promc
	pro.IncPidServicePortMap = ana.IncPidServicePortMap

	// 状态检查
	err = pro.statusTelegraf()
	if err != nil {
		_ = message.Feishu(err.Error())
		return err
	}

	if pro.promconfig.Config.CmdType == "query" {

		return pro.Read()
	} else if pro.promconfig.Config.CmdType == "delete" {

		return pro.Delete()
	} else if pro.promconfig.Config.CmdType == "update" {

		return pro.Update()
	} else if pro.promconfig.Config.CmdType == "update_force" {
		// 比较特殊
		pro.IncPidServicePortMap = ana.PidServicePortMap
		return pro.UpdateForce()

	} else {
		// toDo: not support
		return errors.New("only support query|delete|update|update_force ")
	}

}


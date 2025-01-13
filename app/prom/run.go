package prom

import (
	"bytes"
	"discovery/app/anaylze"
	"discovery/app/load"
	"discovery/app/operate"
	"discovery/pkg"
	"discovery/pkg/logger"
	"discovery/pkg/message"
	"discovery/pkg/setting"
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

type Prom struct {

	IncPidServicePortMap	 map[string]int        // 增量
	fileMap 				 map[int]PortTag
	promconfig               *load.PromConfig
	Templ 					 string
	TelegrafConfig
}

func NewProm(Basec *load.BaseConfig, Ana *anaylze.Analyze) operate.Operation {

	pro := &Prom{}
	promc, _ := load.LoadPromConfig(Basec)
	pro.promconfig = promc
	pro.IncPidServicePortMap = Ana.IncPidServicePortMap
	return pro
}

func (pro *Prom)incTags() (err error) {

	s := &Sink2Disk{}
	s.fname = setting.AppSetting.PidServiceTagFile
	s.IncPidServicePortMap = pro.IncPidServicePortMap
	data, err := s.Run()
	if err != nil {
		return
	}
	// portTag file
	pro.fileMap = data

	MiddleWares := []MiddleWare{}
	// 因为服务重启pid会变化，如果discovery不执行 update_force, 文件PidServiceHisFile 同一个端口必然存在多个相同的port
	// 所以IncPidServicePortMap按照port获取需要去除重复
	portMap := make(map[int]bool)
	for pid_service, port := range pro.IncPidServicePortMap {

		logger.Debug("pid_service:", pid_service, "port:", port)
		if portMap[port] {
			logger.Warn(fmt.Sprintf("port %d is duplicate, skip it", port))
			continue
		}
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

		// 将端口添加到 portMap 中
		portMap[port] = true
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

func (pro *Prom)Delete() (err error){
	if err = pro.Query(); err != nil {
		return
	}
	if err = pro.delete(); err != nil {
		return
	}
	return
}

func (pro *Prom)delete() (err error) {

	err_cnt := 0
	logger.Info("delete file ", setting.ProSetting.PromeTelegrafConf)
	err = os.RemoveAll(setting.ProSetting.PromeTelegrafConf)
	if os.IsNotExist(err) {
		//
	} else if err != nil {
		return err
	}
	err = pro.restartTelegraf()
	if err != nil {
		logger.Error( fmt.Sprintf("restartTelegraf with error %s ", err.Error()))
		err_cnt ++
	}
	dba := NewDBAPlatform(pro.IncPidServicePortMap)
	if dba == nil {
		err_cnt ++
	}
	err = dba.DeRegister()
	if err != nil {
		logger.Error(fmt.Sprintf("DBADeRegister with error %s ", err.Error()))
		err_cnt ++
	}
	if err_cnt > 0 {
		return errors.New("delete failed with err_cnt > 0")
	}
	logger.Info("delete success with telegraf and etcd")

	return
}

func (prom *Prom)statusTelegraf() (err error) {

	var stdout, stderr bytes.Buffer

	stat_check := ""
	is6, err := pkg.IsCentOS6()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	logger.Debug("is6:", is6)
	if is6 {
		// centos 6：建议用 1.14，避免telegraf启动的bug。但是1.14不支持 redis sentinel
		stat_check = "/etc/init.d/telegraf status"
	} else {
		// centos 7：建议用 1.31
		stat_check = "systemctl status telegraf"
	}
	logger.Debug(stat_check)
	// status telegraf
	cmd := exec.Command("bash", "-c", stat_check)

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	outStr, errStr := string(stdout.Bytes()), string(stderr.Bytes())
	logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))

	if err != nil || errStr != "" {
		logger.Error(fmt.Sprintf("err = %s, errStr = %s",err, errStr))
		return errors.New(fmt.Sprintf("%s failed",stat_check))
	} else {
		logger.Info(fmt.Sprintf("%s ok",stat_check))
		return nil
	}
}

func (pro *Prom)restartTelegraf() (err error) {

	stat_check := ""
	is6, err := pkg.IsCentOS6()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	if is6 {
		stat_check = "/etc/init.d/telegraf restart"
	} else {
		stat_check = "systemctl restart telegraf"
	}
	logger.Debug(stat_check)
	// restart telegraf
	cmd := exec.Command("bash", "-c", stat_check)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	outStr, errStr := string(stdout.Bytes()), string(stderr.Bytes())
	logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))

	if err != nil || errStr != "" {
		logger.Error(fmt.Sprintf("%s failed",stat_check))
		return err
	} else {
		logger.Info(fmt.Sprintf("%s ok",stat_check))
	}

	return pro.statusTelegraf()
}

func (pro *Prom)Update() (err error) {

	if err = pro.Query(); err != nil {
		return
	}
	if err = pro.incTags(); err != nil {
		return
	}
	if err = pro.print(); err != nil {
		return
	}
	if err = pro.GetServices(); err != nil {
		return
	}
	if err = pro.GenTemplate(); err != nil {
		return
	}
	return
}

func (pro *Prom)Query() (err error) {

	// 状态检查
	if err = pro.statusTelegraf(); err != nil {
		logger.Error(err.Error())
		_ = message.Feishu("statusTelegraf failed")
	}
	return nil
}

func (pro *Prom)UpdateForce() (err error) {

	if err = pro.Delete(); err != nil {
		return err
	}
	return pro.Update()
}


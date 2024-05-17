package n9ev3

import (
	"bytes"
	"discovery/app/anaylze"
	"discovery/app/load"
	"discovery/pkg/setting"
	"errors"
	"fmt"
	"github.com/sirupsen/logrus"
	"os/exec"
	"strings"
)


type N9eV3 struct {

	Analyze 						*anaylze.Analyze
	N9econfig                       *load.N9eConfig
	n9eBranchIdMap        			map[int]int

}

// 迁移到app-n9ev3
func (n9ev3 *N9eV3)getBranchIds() error {

	// 生成需要插入的n9e branch的记录
	var branch int
	//logrus.Info("ana.NetstatServiceMap:", ana.NetstatServiceMap)
	// 生成待更新的分支

	ServiceMap := map[string]int{}
	// 20230316，修复注册到n9e v3失败;
	// INFO[0000] ana.PidServicePortMap:map[21373:::mysqld:[3306] 2735:::redis-server:[6379] 2788:::redis-sentinel:[11000] 8907:::mongod:[27017]]
	for pid_service, _ := range n9ev3.Analyze.PidServicePortMap {
		ServiceMap[strings.Split(pid_service, ":::")[1]] = 0
	}
	// ServiceMap: map[13762:0 19679:0 28519:0 29059:0 3679:0]
	fmt.Println("ServiceMap:", ServiceMap)
	// ServiceMap: map[mongod:0 mysqld:0 redis-sentinel:0 redis-server:0]
	currService := make(map[int]int)
	for service, _ := range ServiceMap {
		branch = n9ev3.N9econfig.ServiceBranchMap[service]
		if branch > 0 {
			//logrus.Debug("branch:", branch)
			currService[branch] = 0
		}
	}
	n9ev3.n9eBranchIdMap = currService
	//logrus.Debug("currService:", currService)
	return nil

}

func (n9ev3 *N9eV3)deletePorts() error {

	var cmd *exec.Cmd
	var err error
	// delete folder
	// echo "" 规避/usr/local/n9e-agent/etc/port/下面有目录，删除不掉
	// /bin/rm: cannot remove ‘/usr/local/n9e-agent/etc/port/’: Is a directory
	force_cmd := fmt.Sprintf("/bin/rm -f %s/*", setting.N9eSetting.N9eAGENT)
	//logrus.Debug(force_cmd)
	fmt.Println(force_cmd)
	cmd = exec.Command("/bin/sh", "-c", force_cmd)
	//cmd = exec.Command("/bin/sh", "-c", `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|2181|11111"|grep -v "127.0.0.1"|awk '{print $7,$4}'`)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	outStr, errStr := strings.ReplaceAll(string(stdout.Bytes()), "\n",""), string(stderr.Bytes())
	logrus.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))
	if err != nil {
		logrus.Error(errStr)
		return errors.New(errStr)
	}
	return nil
}

func (n9ev3 *N9eV3)updatePorts() error {

	var cmd *exec.Cmd
	var err error

	// add folder
	add_cmd := fmt.Sprintf("/bin/mkdir -p %s", setting.N9eSetting.N9eAGENT)
	//logrus.Debug(add_cmd)
	fmt.Println(add_cmd)
	cmd = exec.Command("/bin/sh", "-c", add_cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	outStr, errStr := strings.ReplaceAll(string(stdout.Bytes()), "\n",""), string(stderr.Bytes())
	logrus.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))
	if err != nil {
		logrus.Error(errStr)
		return errors.New(errStr)
	}

	// p.ServicePidPortsMap = n9ev3.PidServicePortMap
	//for pid_service, ports_array := range p.ServicePidPortsMap {
	for pid_service, ports_array := range n9ev3.Analyze.PidServicePortMap {

		service := strings.Split(pid_service,":::")[1]
		port := ports_array[0]
		//logrus.Debug("ports_array:", ports_array)
		command_str := fmt.Sprintf("/bin/echo '%s' > %s/%d_%d", service, setting.N9eSetting.N9eAGENT, setting.N9eSetting.N9eFREQUENCE, port)
		//logrus.Debug(command_str)
		fmt.Println(command_str)
		cmd = exec.Command("/bin/sh", "-c", command_str)

		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		err = cmd.Run()
		outStr, errStr := strings.ReplaceAll(string(stdout.Bytes()), "\n",""), string(stderr.Bytes())
		logrus.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))
		if err != nil {
			logrus.Error(errStr)
			return errors.New(errStr)
		}

	}
	return nil
}

func (n9ev3 *N9eV3)RunPorts() error {

	var err error

	fmt.Println("***************db port monitor*********************")

	// select
	// update
	// update_force
	// delete

	if 	n9ev3.N9econfig.Config.CmdType == "query" {
		return nil
	} else if n9ev3.N9econfig.Config.CmdType == "delete" {

		return n9ev3.deletePorts()
	} else if n9ev3.N9econfig.Config.CmdType == "update" {

		return n9ev3.updatePorts()
	} else if n9ev3.N9econfig.Config.CmdType == "update_force" {

		if err != n9ev3.deletePorts() {
			return err
		}
		if err != n9ev3.updatePorts() {
			return err
		}
		return nil
	} else {
		return errors.New("command not support")
	}

	return nil
}

func (n9ev3 *N9eV3)Run() error {

	// 0 select
	// 1 update
	// 2 force
	// 3 clean

	logrus.Debug("getBranchIds")
	err := n9ev3.getBranchIds()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	logrus.Debug("RunPorts")
	err = n9ev3.RunPorts()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	logrus.Debug("Tenant")
	t := Tenant{}
	err = t.Run(n9ev3)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	logrus.Debug("Instances")
	i := Instances{}
	err = i.Run(n9ev3)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	return nil
}


package n9ev3

import (
	"bytes"
	"discovery/pkg/setting"
	"errors"
	"fmt"
	"github.com/sirupsen/logrus"
	"os/exec"
	"strings"
)

type Port struct {
	CmdType		      		string
	ServicePidPortsMap       map[string][]int    // 出参： pid service = port list
}

func (p *Port)delete() error {

	var cmd *exec.Cmd
	var err error
	// delete folder
	// echo "" 规避/usr/local/n9e-agent/etc/port/下面有目录，删除不掉
	// /bin/rm: cannot remove ‘/usr/local/n9e-agent/etc/port/’: Is a directory
	force_cmd := fmt.Sprintf("/bin/rm -f %s/*", setting.AppSetting.AGENT)
	logrus.Debug(force_cmd)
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

func (p *Port)update() error {

	var cmd *exec.Cmd
	var err error

	// add folder
	add_cmd := fmt.Sprintf("/bin/mkdir -p %s", setting.AppSetting.AGENT)
	logrus.Debug(add_cmd)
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

	for pid_service, ports_array := range p.ServicePidPortsMap {

		service := strings.Split(pid_service,":::")[1]
		port := ports_array[0]
		logrus.Debug("ports_array:", ports_array)
		command_str := fmt.Sprintf("/bin/echo '%s' > %s/%d_%d", service, setting.AppSetting.AGENT, setting.AppSetting.FREQUENCE, port)
		logrus.Debug(command_str)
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


func (p *Port)Run() error {

	var err error

	fmt.Println("***************db port monitor*********************")

	// select
	// update
	// update_force
	// delete
	if p.CmdType == "delete" {
		return p.delete()
	} else if p.CmdType == "update" {
		return p.update()
	} else if p.CmdType == "update_force" {

		if err != p.delete() {
			return err
		}
		if err !=  p.update() {
			return err
		}
		return nil
	} else {
		return errors.New("command not support")
	}

	return nil
}
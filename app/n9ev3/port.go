package n9ev3

import (
	"bytes"
	"discovery/pkg/logger"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Port struct {
	n9ev3 			  *N9eV3
}

func (p *Port)delete() error {

	var cmd *exec.Cmd
	var err error
	// delete folder
	// /bin/rm: cannot remove ‘/usr/local/n9e-agent/etc/port/’: Is a directory
	force_cmd := fmt.Sprintf("/bin/rm -f %s/*", p.n9ev3.N9econfig.N9eAGENT)
	//logger.Debug(force_cmd)
	fmt.Println(force_cmd)
	cmd = exec.Command("/bin/sh", "-c", force_cmd)
	//cmd = exec.Command("/bin/sh", "-c", `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|2181|11111"|grep -v "127.0.0.1"|awk '{print $7,$4}'`)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	outStr, errStr := strings.ReplaceAll(string(stdout.Bytes()), "\n",""), string(stderr.Bytes())
	logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))
	if err != nil {
		logger.Error(errStr)
		return errors.New(errStr)
	}
	return nil
}

func (p *Port)update() error {

	var cmd *exec.Cmd
	var err error

	// add folder

	add_cmd := fmt.Sprintf("/bin/mkdir -p %s", p.n9ev3.N9econfig.N9eAGENT)
	//logger.Debug(add_cmd)
	fmt.Println(add_cmd)
	cmd = exec.Command("/bin/sh", "-c", add_cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	outStr, errStr := strings.ReplaceAll(string(stdout.Bytes()), "\n",""), string(stderr.Bytes())
	logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))
	if err != nil {
		logger.Error(errStr)
		return errors.New(errStr)
	}

	// p.ServicePidPortsMap = n9ev3.PidServicePortMap
	for pid_service, port := range p.n9ev3.PidServicePortMap {

		service := strings.Split(pid_service,":::")[1]
		//logger.Debug("port:", port)
		command_str := fmt.Sprintf("/bin/echo '%s' > %s/%d_%d", service, p.n9ev3.N9econfig.N9eAGENT, p.n9ev3.N9econfig.N9eFREQUENCE, port)
		//logger.Debug(command_str)
		fmt.Println(command_str)
		cmd = exec.Command("/bin/sh", "-c", command_str)

		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		err = cmd.Run()
		outStr, errStr := strings.ReplaceAll(string(stdout.Bytes()), "\n",""), string(stderr.Bytes())
		logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))
		if err != nil {
			logger.Error(errStr)
			return errors.New(errStr)
		}

	}
	return nil
}

func (p *Port)Run(n9ev3 *N9eV3) (err error) {

	p.n9ev3 = n9ev3
	fmt.Println("---------------current port monitor---------------")

	// select
	// update
	// update_force
	// delete

	if 	p.n9ev3.N9econfig.Config.CmdType == "query" {
		return nil
	} else if p.n9ev3.N9econfig.Config.CmdType == "delete" {

		return p.delete()
	} else if p.n9ev3.N9econfig.Config.CmdType == "update" {

		return p.update()
	} else if p.n9ev3.N9econfig.Config.CmdType == "update_force" {

		if err != p.delete() {
			return
		}
		if err != p.update() {
			return
		}
		return nil
	} else {
		return errors.New("command not support")
	}

	return nil
}


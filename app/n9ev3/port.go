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

func (p *Port)Delete() error {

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

func (p *Port)Update() error {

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

func (p *Port)Query() error {
	return nil
}

func (p *Port)UpdateForce() (err error) {
	if err != p.Delete() {
		return
	}
	if err != p.Update() {
		return
	}
	return nil
}


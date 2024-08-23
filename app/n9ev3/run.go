package n9ev3

import (
	"bytes"
	"discovery/app/load"
	"discovery/pkg"
	"discovery/pkg/logger"
	"errors"
	"fmt"
	"os/exec"
)


type N9eV3 struct {

	N9econfig                       *load.N9eConfig
	n9eBranchIdMap        			map[int]int
	PidServicePortMap        		map[string]int        // 出参：n9ev3

}

func CheckN9eAgent() (err error) {

	stat_check := ""
	is6, err := pkg.IsCentOS6()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	if is6 {
		stat_check = "/etc/init.d/n9e-agent status"
	} else {
		stat_check = "systemctl status n9e-agent.service"
	}
	logger.Debug(stat_check)
	// status telegraf
	cmd := exec.Command("bash", "-c", stat_check)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	outStr, errStr := string(stdout.Bytes()), string(stderr.Bytes())
	logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))

	if err != nil || errStr != "" {
		logger.Warn(errStr)
		return errors.New(errStr)
	}
	return nil
}


func (n9ev3 *N9eV3)Run() error {

	// 0 select
	// 1 update
	// 2 force
	// 3 clean

	// 检查

	// 检查agent运行状态
	err := CheckN9eAgent()
	if err != nil {
		return err
	}

	// 检查本客户端是否注册到tiger的租户
	t := Tenant{}
	err = t.Run(n9ev3)
	if err != nil {
		return err
	}

	// 注册

	// n9e端口存活监控
	p := Port{}
	err = p.Run(n9ev3)
	if err != nil {
		return err
	}

	// 挂载到n9e的分支上
	i := Instances{}
	err = i.Run(n9ev3)
	if err != nil {
		return err
	}

	return nil
}


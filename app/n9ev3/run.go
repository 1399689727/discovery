package n9ev3

import (
	"bytes"
	"discovery/app/anaylze"
	"discovery/app/load"
	"discovery/app/operate"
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

func CreateN9eV3(Basec *load.BaseConfig, Ana *anaylze.Analyze) operate.Operation {

	n9ec, _ := load.LoadN9eConfig(Basec)
	// n9ev3
	n9ev3 := &N9eV3{}
	n9ev3.PidServicePortMap = Ana.PidServicePortMap
	n9ev3.N9econfig = n9ec
	return n9ev3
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
		return errors.New(fmt.Sprintf("%s failed",stat_check))
	}
	return nil
}

func (n9ev3 *N9eV3)Query() error {
	// 检查agent运行状态
	if err := CheckN9eAgent(); err != nil {
		return err
	}
	return nil
}

func (n9ev3 *N9eV3)Update() error {

	// 检查agent运行状态
	if err := CheckN9eAgent(); err != nil {
		return err
	}

	// 检查本客户端是否注册到tiger的租户
	t := Tenant{n9ev3: n9ev3}
	if err := t.Run(); err != nil {
		return err
	}

	// n9e端口存活监控
	p := Port{n9ev3: n9ev3}
	if err := p.Update(); err != nil {
		return err
	}
	// instance
	i, err := NewInstance(n9ev3)
	if err != nil {
		return err
	}
	if err = i.Update(); err != nil {
		return err
	}
	return nil
}

func (n9ev3 *N9eV3)Delete() error {

	// 检查agent运行状态
	if err := CheckN9eAgent(); err != nil {
		return err
	}
	// 检查本客户端是否注册到tiger的租户
	t := Tenant{n9ev3: n9ev3}
	if err := t.Run(); err != nil {
		return err
	}
	// n9e端口存活监控
	p := Port{n9ev3: n9ev3}
	if err := p.Delete(); err != nil {
		return err
	}
	// instance
	i, err := NewInstance(n9ev3)
	if err != nil {
		return err
	}
	if err = i.Delete(); err != nil {
		return err
	}
	return nil
}

func (n9ev3 *N9eV3)UpdateForce() error {

	if err := n9ev3.Delete(); err != nil {
		return err
	}
	if err :=n9ev3.Update(); err != nil {
		return err
	}
	return nil
}

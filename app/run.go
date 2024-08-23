package app

import (
	"discovery/app/anaylze"
	"discovery/app/load"
	"discovery/app/n9ev3"
	"discovery/app/prom"
	"discovery/pkg/logger"
	"discovery/pkg/message"
	"errors"
	"fmt"
)

type APP struct {

	basec *load.BaseConfig
	ana	  *anaylze.Analyze
}


func (app *APP)n9e() error {

	fmt.Println("*******************n9ev3*******************")

	n9ec, err := load.LoadN9eConfig(app.basec)
	if err != nil {
		return err
	}
	// n9ev3
	n9ev3 := &n9ev3.N9eV3{}
	n9ev3.PidServicePortMap = app.ana.PidServicePortMap
	n9ev3.N9econfig = n9ec
	err = n9ev3.Run()
	if err != nil {
		return err
	}
	return nil
}

func (app *APP)prom() error {

	fmt.Println("*******************prometheus*******************")

	// prometheus
	promc, err := load.LoadPromConfig(app.basec)
	if err != nil {
		return err
	}

	pro := &prom.Prom{}
	if err = pro.Run(app.ana, promc); err != nil {
		return err
	}
	return nil
}


func Run(cmd_type string) (err error) {

	basec, err := load.LoadBaseConfig(cmd_type)
	if err != nil {
		logger.Error(err.Error())
		_ = message.Feishu("load base config failed")
		return err
	}

	ana := &anaylze.Analyze{}

	// 分析DB机器上需要被监控的服务；
	if err = ana.Run(basec); err != nil {
		logger.Error(err.Error())
		_ = message.Feishu("run analyze failed")
		return err
	}

	app := &APP{}
	app.ana = ana
	app.basec = basec
	if basec.SwitchOn == "n9e" {
		err = app.n9e()
		if err != nil {
			logger.Error(err.Error())
			_ = message.Feishu("run n9e failed")
		}
		return nil
	} else if  basec.SwitchOn == "prom" {
		err = app.prom()
		if err != nil {
			logger.Error(err.Error())
			_ = message.Feishu("run prom failed")
		}
		return nil
	} else if basec.SwitchOn == "both" {
		err1 := app.n9e()
		if err1 != nil {
			logger.Error(err1)
			_ = message.Feishu("run n9e failed")
		}
		err2 := app.prom()
		if err2 != nil {
			logger.Error(err2)
			_ = message.Feishu("run prom failed")
		}
		return nil
	} else {
		return errors.New("parameter only support n9e|prom|both")
	}


}


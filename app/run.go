package app

import (
	"discovery/app/anaylze"
	"discovery/app/load"
	"discovery/app/n9ev3"
	"discovery/app/prom"
	"errors"
	"github.com/sirupsen/logrus"
)

type APP struct {

	basec *load.BaseConfig
	ana	  *anaylze.Analyze
}


func (app *APP)n9e() error {

	logrus.Debug("load n9e config")
	n9ec, err := load.LoadN9eConfig(app.basec)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	// n9ev3
	logrus.Debug("run n9ev3")
	n9ev3 := &n9ev3.N9eV3{}
	n9ev3.Analyze = app.ana
	n9ev3.N9econfig = n9ec
	err = n9ev3.Run()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	return nil
}

func (app *APP)prom() error {

	// prometheus
	promc, err := load.LoadPromConfig(app.basec)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	logrus.Info("prometheus..")
	n9ev5 := &prom.Prom{}
	if err = n9ev5.Run(app.ana, promc); err != nil {
		logrus.Error(err.Error())
		return err
	}
	return nil
}


func Run(cmd_type string) (err error) {

	basec, err := load.LoadBaseConfig(cmd_type)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	ana := &anaylze.Analyze{}

	// 分析DB机器上需要被监控的服务；
	if err = ana.Run(basec); err != nil {
		logrus.Error(err.Error())
		return err
	}

	// toDo: 增加接口查询业务线、集群、实例等信息

	app := &APP{}
	app.ana = ana
	app.basec = basec
	if basec.SwitchOn == "n9e" {
		err = app.n9e()
		if err != nil {
			logrus.Error(err.Error())
			return err
		} else {
			return nil
		}

	} else if  basec.SwitchOn == "prom" {
		err = app.prom()
		if err != nil {
			logrus.Error(err.Error())
			return err
		} else {
			return nil
		}
	} else if basec.SwitchOn == "both" {
		err := app.n9e()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
		err = app.prom()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
		return nil
	} else {
		return errors.New("only support n9e|prom|both")
	}


}


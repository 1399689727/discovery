package app

import (
	"discovery/app/analyze"
	"discovery/app/config"
	"discovery/app/n9e"
	"discovery/app/operation"
	"discovery/app/telegraf"
	"discovery/pkg/logger"
	"discovery/pkg/notify"
)

func Run(cmdType string) (err error) {

	basec, err := config.LoadBaseConfig(cmdType)
	if err != nil {
		logger.Error(err.Error())
		_ = notify.Feishu("load base config failed")
		return err
	}

	ana := &analyze.Analyze{Config: basec}

	// 分析DB机器上需要被监控的服务；
	if err = ana.Run(); err != nil {
		logger.Error(err.Error())
		_ = notify.Feishu("run analyze failed")
		return err
	}

	monitors := []operation.Operation{}
	if basec.SwitchOn == "n9e" || basec.SwitchOn == "both" {
		v3 := n9e.NewN9eV3(basec, ana)
		monitors = append(monitors, v3)
	}
	if basec.SwitchOn == "prom" || basec.SwitchOn == "both" {
		telegrafOp := telegraf.NewTelegraf(basec, ana)
		monitors = append(monitors, telegrafOp)
	}

	for _, m := range monitors {
		if cmdType == "query" {
			if err = m.Query(); err != nil {
				logger.Error(err.Error())
				_ = notify.Feishu("run read failed")
			}
		} else if cmdType == "update" {
			if err = m.Update(); err != nil {
				logger.Error(err.Error())
				_ = notify.Feishu("run update failed")
			}
		} else if cmdType == "update_force" {
			if err = m.UpdateForce(); err != nil {
				logger.Error(err.Error())
				_ = notify.Feishu("run update_force failed")
			}
		} else if cmdType == "delete" {
			if err = m.Delete(); err != nil {
				logger.Error(err.Error())
				_ = notify.Feishu("run delete failed")
			}
		}
	}
	return nil

}

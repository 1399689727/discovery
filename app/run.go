package app

import (
	"discovery/app/anaylze"
	"discovery/app/load"
	"discovery/app/n9ev3"
	"discovery/app/operate"
	"discovery/app/prom"
	"discovery/pkg/logger"
	"discovery/pkg/message"
)


func Run(cmd_type string) (err error) {

	basec, err := load.LoadBaseConfig(cmd_type)
	if err != nil {
		logger.Error(err.Error())
		_ = message.Feishu("load base config failed")
		return err
	}

	ana := &anaylze.Analyze{Config: basec}

	// 分析DB机器上需要被监控的服务；
	if err = ana.Run(); err != nil {
		logger.Error(err.Error())
		_ = message.Feishu("run analyze failed")
		return err
	}

	monitors := []operate.Operation{}
	if basec.SwitchOn == "n9e" || basec.SwitchOn == "both" {
		v3 := n9ev3.CreateN9eV3(basec, ana)
		monitors = append(monitors, v3)
	} else if  basec.SwitchOn == "prom" || basec.SwitchOn == "both" {
		prom := prom.CreateProm(basec, ana)
		monitors = append(monitors, prom)
	}

	for _, m := range monitors {
		if cmd_type == "query" {
			if err = m.Query(); err != nil {
				logger.Error(err.Error())
				_ = message.Feishu("run read failed")
			}
		} else if cmd_type == "update" {
			if err = m.Update(); err != nil {
				logger.Error(err.Error())
				_ = message.Feishu("run update failed")
			}
		} else if cmd_type == "update_force" {
			if err = m.UpdateForce(); err != nil {
				logger.Error(err.Error())
				_ = message.Feishu("run update_force failed")
			}
		} else if cmd_type == "delete" {
			if err = m.Delete(); err != nil {
				logger.Error(err.Error())
				_ = message.Feishu("run delete failed")
			}
		}
	}
	return nil

}

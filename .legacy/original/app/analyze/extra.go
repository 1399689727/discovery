package analyze

import (
	"discovery/app/servicehistory"
	"discovery/pkg/logger"
	"strings"
)

func (ana *Analyze) getUniqMonitorPort() (err error) {

	PidServicePortMap := map[string]int{}

	for pidService, ports := range ana.pidServicePortsMap {
		logger.Debug(pidService)
		service := strings.Split(pidService, ":::")[1]
		switch service {
		case "mysqld":
			PidServicePortMap[pidService] = ports[0]
		case "redis-server":
			// #bind 172.30.65.37 不配置bind关系会存在tcp和tcp6
			// tcp        0      0 0.0.0.0:6381            0.0.0.0:*               LISTEN      20147/redis-server
			// tcp6       0      0 :::6381                 :::*                    LISTEN      20147/redis-server
			PidServicePortMap[pidService] = ports[0]
		case "codis-proxy":
			for _, p := range ports {
				if p >= 19000 && p < 19009 {
					PidServicePortMap[pidService] = p
				}
			}
		case "mongod":
			PidServicePortMap[pidService] = ports[0]
		case "beam.smp":
			for _, p := range ports {
				if p >= 15672 && p < 15692 {
					PidServicePortMap[pidService] = p
				}
			}
		case "kafka":
			// 3014 为kafka jmx端口 和 9094 为kafka broker端口
			for _, p := range ports {
				if (p >= 9092 && p < 9099) || (p >= 19092 && p < 19099) {
					PidServicePortMap[pidService] = p
				}
			}
		case "zookeeper":
			for _, p := range ports {
				if p >= 2181 && p < 2189 {
					PidServicePortMap[pidService] = p
				}
			}
		case "nacos":
			for _, p := range ports {
				if p >= 8848 && p < 8858 {
					PidServicePortMap[pidService] = p
				}
			}
		case "etcd":
			PidServicePortMap[pidService] = ports[0]
		case "canal-server":
			PidServicePortMap[pidService] = ports[len(ports)-1]
		default:
			PidServicePortMap[pidService] = ports[0]
		}
	}

	ana.PidServicePortMap = PidServicePortMap
	logger.Debug("ana.PidServicePortMap:", ana.PidServicePortMap)

	return
}

func (ana *Analyze) getIncService() (err error) {

	s := servicehistory.NewHistoryStore(ana.Config.PidServiceHisFile, ana.PidServicePortMap)

	if ana.Config.CmdType == "query" {
		if err = s.Query(); err != nil {
			return
		}
	} else if ana.Config.CmdType == "delete" {

		if err = s.Delete(); err != nil {
			return
		}
		ana.IncPidServicePortMap = s.FileMap
	} else if ana.Config.CmdType == "update" {

		if err = s.Update(); err != nil {
			return
		}
		ana.IncPidServicePortMap = s.FileMap
	} else if ana.Config.CmdType == "update_force" {

		if err = s.UpdateForce(); err != nil {
			return
		}
		ana.IncPidServicePortMap = s.FileMap
	}
	return

}

package anaylze

import (
	"bytes"
	"discovery/pkg/logger"
	"discovery/pkg/message"
	"discovery/pkg/setting"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Exporters struct {
	ana *Analyze
	ServiceExporterMap map[string]*Exporter
}

type Exporter struct {
	Port	 int
	Alive	 bool
}

func FixExporters(ana *Analyze) (tmpPidServicePortMap map[string]int, err error) {

	// fix kafka exporter
	exp := &Exporters{ana: ana}
	err = exp.checkExporter(); if err != nil {
		return
	}
	tmpPidServicePortMap, err = exp.fixStatusExporter(); if err != nil {
		return
	}
	return
}

func isExporterAlive(service string, port int) (bool, error) {

	var cmd_byte_result []byte
	var err error
	// 精确匹配
	cmd_command := fmt.Sprintf("netstat -tlnp|grep -w %d", port)
	logger.Debug("ps_cmd: ", cmd_command)
	cmd_raw_result := exec.Command("/bin/sh", "-c", cmd_command)

	cmd_byte_result, err = cmd_raw_result.Output()
	if string(cmd_byte_result) == "" {
		logger.Debug(fmt.Sprintf("netstat -tlnp|grep -w %d not found", port))
		return false, nil
	} else if err != nil {
		logger.Error(err.Error())
		return false, errors.New(fmt.Sprintf("netstat -tlnp|grep -w %d error", port))
	}
	cmd_str_result := strings.TrimSpace(string(cmd_byte_result))
	//logger.Debug(fmt.Sprintf("cmd_str_result: %s", cmd_str_result))
	// logger.Debug(fmt.Sprintf("ps_str_result: %s service_tag: %s",ps_str_result, service_tag))
	if strings.Contains(cmd_str_result, service) {
		return true, nil
	} else {
		return false, nil
	}
}


func (exp *Exporters)checkExporter() (err error) {

	ServiceExporterMap := map[string]*Exporter{}
	for pid_service, port := range exp.ana.PidServicePortMap {

		service := strings.Split(pid_service, ":::")[1]
		exporter_port := 0
		switch service {
		case "kafka":
			if port >= 19092 && port <= 19099 {
				gap := port - 19092
				exporter_port = 3002 + gap
			} else if port >= 9092 && port <= 9099 {
				gap := port - 9092
				exporter_port = 3002 + gap
			} else {
				logger.Warn(fmt.Sprintf("kafka port is illegal: %d", port))
				message.Feishu(fmt.Sprintf("kafka port is illegal: %d", port))
				continue
			}
		default:
			continue
		}
		is_alive, err := isExporterAlive(service, exporter_port)
		if err != nil {
			logger.Error(err.Error())
			return errors.New(fmt.Sprintf("%s exporter_alive error", service))
		}
		exporter := &Exporter{}
		exporter.Port = exporter_port
		exporter.Alive = is_alive
		service_port := fmt.Sprintf("%s:::%d", service, port)
		ServiceExporterMap[service_port] = exporter

	}
	exp.ServiceExporterMap = ServiceExporterMap
	logger.Debug("ana.ServiceExporterMap:", exp.ServiceExporterMap)
	return
}


func getPid(kafka_server string) (pid string, err error){

	// 使用 pgrep 查找启动的进程 PID
	pgrep_command := fmt.Sprintf("pgrep -f 'kafka_exporter --kafka.server=%s'", kafka_server)
	cmd := exec.Command("bash",
		"-c",
		pgrep_command,
	)
	logger.Debug("cmd_command: ", cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	if err != nil {
		logger.Error(err.Error())
		return "", errors.New("cmd.Run() failed")
	}
	pidStr, errStr := strings.TrimSpace(string(stdout.Bytes())), string(stderr.Bytes())
	logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", pidStr, errStr))
	if pidStr == "" {
		return "", nil
	}

	return pidStr, nil

}


func (exp *Exporters)fixStatusExporter() (tmpPidServicePortMap map[string]int, err error) {

	tmpPidServicePortMap = map[string]int{}
	for service_port, exporter := range exp.ServiceExporterMap {

		service := strings.Split(service_port, ":::")[0]
		port := strings.Split(service_port, ":::")[1]
		switch service {
		case "kafka":
			if exporter.Alive == false {

				kafka_server := fmt.Sprintf("%s:%s",setting.AppSetting.IP, port)
				logger.Warn(fmt.Sprintf("%s exporter not alive, starting...", kafka_server))
				exporter_cmd := fmt.Sprintf("nohup /data0/scripts/install//kafka_exporter --kafka.server=%s --web.listen-address=:%d > /dev/null 2>&1 &", kafka_server, exporter.Port)
				cmd := exec.Command("bash",
					"-c",
					exporter_cmd,
				)
				//logger.Debug("cmd_command: ", cmd)
				var stdout, stderr bytes.Buffer
				cmd.Stdout = &stdout
				cmd.Stderr = &stderr
				err = cmd.Run()
				if err != nil {
					logger.Error(err.Error())
					return nil, errors.New("cmd.Run() failed")
				}
				outStr, errStr := string(stdout.Bytes()), string(stderr.Bytes())
				logger.Debug(fmt.Sprintf("out:\n%s\nerr:\n%s\n", outStr, errStr))

				var pidStr string
				for i:=0; i<5; i++ {
					pidStr, err = getPid(kafka_server)
					if err != nil {
						return nil, errors.New(fmt.Sprintf("%s exporter getPid error", kafka_server))
					}
					if pidStr != "" {
						break
					}
					time.Sleep(1 * time.Second)
				}
				if pidStr == "" {
					return nil, errors.New(fmt.Sprintf("%s exporter final restart error", kafka_server))
				}
				pid_service := fmt.Sprintf("%s:::kafka_exporter", pidStr)
				tmpPidServicePortMap[pid_service] = exporter.Port
			}

		default:
			continue
		}

	}
	return tmpPidServicePortMap, nil

}



package main

import (
	"errors"
	"fmt"
	"log"
	"os/exec"
	"strings"
)

func isExporterAlive(service string, port int) (bool, error) {

	var cmd_byte_result []byte
	var err error
	// 精确匹配
	cmd_command := fmt.Sprintf("netstat -tlnp|grep -w %d", port)
	fmt.Println("ps_cmd: ", cmd_command)
	cmd_raw_result := exec.Command("/bin/sh", "-c", cmd_command)

	cmd_byte_result, err = cmd_raw_result.Output()
	if err != nil {
		fmt.Println(err.Error())
		return false, errors.New(fmt.Sprintf("netstat -tlnp|grep -w %d error", port))
	}
	cmd_str_result := strings.TrimSpace(string(cmd_byte_result))
	fmt.Println(fmt.Sprintf("cmd_str_result: %s", cmd_str_result))
	// logger.Debug(fmt.Sprintf("ps_str_result: %s service_tag: %s",ps_str_result, service_tag))
	if strings.Contains(cmd_str_result, service) {
		return true, nil
	} else {
		return false, nil
	}
}

func main() {

	//port := 9092
	port := 3002
	service := "kafka"
	// 调用检查函数
	isRunning, err := isExporterAlive(service, port)
	if err != nil {
		log.Fatalf("Error: %s\n", err)
	}

	if isRunning {
		log.Printf("Service %s is running on port %d\n", service, port)
	} else {
		log.Printf("Service %s is not running on port %d\n", service, port)
	}
}
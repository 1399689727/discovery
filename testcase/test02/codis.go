package main

import (
	"bytes"
	"fmt"
	"github.com/sirupsen/logrus"
	"os/exec"
	"strings"
)

func main() {

	find_config := fmt.Sprintf("find  /data0/codis* -name 'redis*.conf'|grep -v grep|grep %d", 6379)
	cmd := exec.Command("bash", "-c", find_config)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	config_file, errStr := strings.ReplaceAll(strings.ReplaceAll(string(stdout.Bytes()),"\n", ""), "\"", ""), string(stderr.Bytes())
	if err != nil {
		logrus.Error("cmd.Run() failed with %s\n", errStr)
		return
	}
	fmt.Println(config_file)

}

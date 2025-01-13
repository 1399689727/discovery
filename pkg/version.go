package pkg

import (
	"discovery/pkg/logger"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)


func IsCentOS6() (bool, error) {

	//fmt.Printf("Operating System: %s\n", runtime.GOOS)
	//fmt.Printf("Architecture: %s\n", runtime.GOARCH)

	osVersion, err := getOSVersion()
	if err != nil {
		logger.Error("Error getting OS version: %v\n", err)
		return false, err
	} else {
		logger.Debug(fmt.Sprintf("OS Version: %s\n", osVersion))
	}
	return isCentOS6(osVersion), nil
}

func getOSVersion() (string, error) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "ver")
	case "linux":
		// Check if the system is Red Hat 6
		if _, err := exec.Command("cat", "/etc/redhat-release").Output(); err == nil {
			cmd = exec.Command("cat", "/etc/redhat-release")
		} else {
			cmd = exec.Command("cat", "/etc/os-release")
		}
	case "darwin":
		cmd = exec.Command("sw_vers", "-productVersion")
	default:
		return "", fmt.Errorf("unsupported platform")
	}

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func isCentOS6(osVersion string) bool {
	// Define the regex pattern to match CentOS 6 versions
	pattern := `(?i)CentOS release 6`
	matched, _ := regexp.MatchString(pattern, osVersion)
	return matched
}

func IsMongoBig36(version string) (bool, error) {
	// Define the regex pattern to match CentOS 6 versions
	// 编译正则表达式
	re := regexp.MustCompile(`[0-9]+`)

	// 提取所有匹配的数字
	matches := re.FindAllString(version, -1)

	var result strings.Builder
	// 打印结果
	for _, match := range matches {

		result.WriteString(match)
	}
	logger.Debug(result.String())  // 输出: 10050

	// 将字符串转换为整数
	num, err := strconv.Atoi(result.String())
	if err != nil {
		fmt.Println("Error:", err)
		return false, err
	}
	// telegraf用的mongodb库要求的MongoDB 3.6 and higher.
	if num >= 360 {
		return true, nil
	} else {
		return false, nil
	}
}
package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
)

func main() {
	fmt.Printf("Operating System: %s\n", runtime.GOOS)
	fmt.Printf("Architecture: %s\n", runtime.GOARCH)

	osVersion, err := getOSVersion()
	if err != nil {
		fmt.Printf("Error getting OS version: %v\n", err)
	} else {
		fmt.Printf("OS Version: %s\n", osVersion)
	}
	if isCentOS6(osVersion) {
		fmt.Println("This is CentOS 6.")
	} else {
		fmt.Println("This is not CentOS 6.")
	}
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

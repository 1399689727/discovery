package util

import (
	"os/exec"
	"path/filepath"
	"strings"
	"fmt"
	"os"
)

func GetPath() string {

	file, _ := exec.LookPath(os.Args[0])
	path, _ := filepath.Abs(file)
	index := strings.LastIndex(path, string(os.PathSeparator))
	path = path[:index]
	fmt.Println(path)
	return path
}
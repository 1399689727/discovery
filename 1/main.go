package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"os/exec"
)

func main() {

	file, _ := exec.LookPath(os.Args[0])
	path, _ := filepath.Abs(file)
	index := strings.LastIndex(path, string(os.PathSeparator))
	path = path[:index]
	fmt.Println(path)
}


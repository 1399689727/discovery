package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {

	fname := " /etc/telegraf/telegraf.d/telegraf.conf"
	dirname := filepath.Dir(fname)
	if _, err := os.Stat(dirname); os.IsNotExist(err) {
		err := os.MkdirAll(dirname, os.ModePerm)
		if err != nil {
			fmt.Println("Error creating directory:", err)
		} else {
			fmt.Println("Directory created successfully")
		}
	}
}
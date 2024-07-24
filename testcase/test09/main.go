package main

import (
	"discovery/test09/logger"
	"github.com/sirupsen/logrus"
	"os"
)


func main() {
	// 设置 logrus 全局日志级别
	logger.Log.SetLevel(logrus.DebugLevel)

	// 示例日志记录
	logger.Info("This is an info message")
	logger.Warn("This is a warning message")
	logger.Error("This is an error message")

	// 触发一个错误，演示带有调用者信息的日志记录
	filePath := "nonexistent.txt"
	_, err := os.Open(filePath)
	if err != nil {
		logger.Error("Failed to open file: ", err)
	}
}
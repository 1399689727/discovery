package logger

import (
	"github.com/sirupsen/logrus"
	"io"
	"os"
	"runtime"
)

// Log 是一个全局的 logrus.Logger 实例
var Log *logrus.Logger

// 定义ANSI颜色转义序列
const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
)

// CustomFormatter 定义一个自定义的日志格式化器
type CustomFormatter struct {
	logrus.TextFormatter
}

// Format 根据日志级别设置颜色并格式化日志条目
func (f *CustomFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	output, err := f.TextFormatter.Format(entry)
	if err != nil {
		return nil, err
	}

	switch entry.Level {
	case logrus.InfoLevel:
		return []byte(Green + string(output) + Reset), nil
	case logrus.WarnLevel:
		return []byte(Yellow + string(output) + Reset), nil
	case logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel:
		return []byte(Red + string(output) + Reset), nil
	default:
		return output, nil
	}
}

func init() {

	// 打开日志文件，使用追加模式
	file, err := os.OpenFile("discovery.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		logrus.Fatalf("无法打开日志文件: %v", err)
	}
	// 设置多个日志输出目标：文件和控制台
	multiWriter := io.MultiWriter(file, os.Stdout)

	Log = logrus.New()
	//Log.SetFormatter(&logrus.TextFormatter{
	//	FullTimestamp: true,
	//})
	Log.SetFormatter(&CustomFormatter{
		TextFormatter: logrus.TextFormatter{
			FullTimestamp: true,
		},
	})
	Log.SetOutput(multiWriter)
	// 设置日志格式
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	Log.SetLevel(logrus.InfoLevel)
}

// logWithCaller 是一个私有函数，用于记录带有调用者信息的日志
func logWithCaller(level logrus.Level, args ...interface{}) {
	_, file, line, ok := runtime.Caller(2) // 调用层级可能需要根据具体情况调整
	if ok {
		Log.WithFields(logrus.Fields{
			"file": file,
			"line": line,
		}).Log(level, args...)
	} else {
		Log.Log(level, args...)
	}
}

// Error 记录错误级别的日志，并带有调用者信息
func Error(args ...interface{}) {
	logWithCaller(logrus.ErrorLevel, args...)
}

// Warn 记录警告级别的日志，并带有调用者信息
func Warn(args ...interface{}) {
	logWithCaller(logrus.WarnLevel, args...)
}

// Info 记录信息级别的日志，并带有调用者信息
func Info(args ...interface{}) {
	logWithCaller(logrus.InfoLevel, args...)
}

// Debug 记录调试级别的日志，并带有调用者信息
func Debug(args ...interface{}) {
	logWithCaller(logrus.DebugLevel, args...)
}

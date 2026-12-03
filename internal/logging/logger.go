// 文件功能：提供轻量日志接口及基于标准库 log 的实现。
package logging

import "log"

// Logger 将日志输出封装为应用可注入的依赖。
type Logger struct {
	standard *log.Logger
	debug    bool
}

// New 创建写入标准错误的日志器。
func New() Logger {
	return Logger{standard: log.New(log.Writer(), "discovery ", log.LstdFlags|log.LUTC)}
}

// Error 记录错误级别消息。
func (l Logger) Error(message string) {
	if l.standard == nil {
		log.Print("discovery error: " + message)
		return
	}
	l.standard.Print("ERROR " + message)
}

// Info 记录一般运行消息。
func (l Logger) Info(message string) {
	if l.standard == nil {
		log.Print("discovery: " + message)
		return
	}
	l.standard.Print(message)
}

// SetDebug 启用调试消息输出。
func (l *Logger) SetDebug(enabled bool) { l.debug = enabled }

// Debug 仅在调试模式启用时记录详细消息。
func (l Logger) Debug(message string) {
	if !l.debug {
		return
	}
	if l.standard == nil {
		log.Print("discovery debug: " + message)
		return
	}
	l.standard.Print("DEBUG " + message)
}

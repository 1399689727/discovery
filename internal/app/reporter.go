// 文件功能：组合结构化日志与通知适配器，供命令用例报告错误。
package app

// ErrorLogger 定义 Runner 所需的最小日志能力。
type ErrorLogger interface{ Error(message string) }

// InfoLogger 定义 Runner 所需的一般运行日志能力。
type InfoLogger interface{ Info(message string) }

// Notifier 定义 Runner 所需的最小通知能力。
type Notifier interface{ Notify(message string) error }

// CombinedReporter 将错误写入日志，并把通知请求转发给通知适配器。
type CombinedReporter struct {
	Logger   ErrorLogger
	InfoLog  InfoLogger
	Notifier Notifier
}

// Info 将一般运行消息交由日志适配器记录。
func (r CombinedReporter) Info(message string) {
	if r.InfoLog != nil {
		r.InfoLog.Info(message)
	}
}

// Error 将错误消息交由日志适配器记录。
func (r CombinedReporter) Error(message string) {
	if r.Logger != nil {
		r.Logger.Error(message)
	}
}

// Notify 将消息交由通知适配器发送。
func (r CombinedReporter) Notify(message string) error {
	if r.Notifier == nil {
		return nil
	}
	return r.Notifier.Notify(message)
}

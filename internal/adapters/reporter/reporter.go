// 文件功能：组合日志与通知适配器，实现应用层报告端口。
package reporter

import (
	"context"

	"discovery/internal/app/ports"
)

// ErrorLogger 定义组合报告器使用的最小错误日志能力。
type ErrorLogger interface{ Error(message string) }

// InfoLogger 定义组合报告器使用的一般运行日志能力。
type InfoLogger interface{ Info(message string) }

// Notifier 定义报告适配器使用的最小通知能力。
type Notifier interface {
	// Notify 发送文本通知。
	Notify(context.Context, string) error
}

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
func (r CombinedReporter) Notify(ctx context.Context, message string) error {
	if r.Notifier == nil {
		return nil
	}
	return r.Notifier.Notify(ctx, message)
}

var _ ports.Reporter = CombinedReporter{}

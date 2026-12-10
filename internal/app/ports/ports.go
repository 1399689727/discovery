// 文件功能：集中定义应用用例需要的外部依赖契约。
package ports

import (
	"context"

	"discovery/internal/domain"
)

// Reporter 提供用例所需的运行信息、错误记录和通知能力。
type Reporter interface {
	// Info 记录一般运行信息。
	Info(message string)
	// Error 记录错误信息。
	Error(message string)
	// Notify 发送错误通知。
	Notify(context.Context, string) error
}

// ExporterManager 定义 Kafka exporter 的检查和显式修复能力。
type ExporterManager interface {
	// Check 只检查快照中的 exporter 状态。
	Check(context.Context, domain.Snapshot) error
	// EnsureRunning 启动缺失的 exporter 并返回补齐后的快照。
	EnsureRunning(context.Context, domain.Snapshot) (domain.Snapshot, error)
}

// Discoverer 从目标 Linux 主机生成规范化服务快照。
type Discoverer interface {
	// Discover 收集本机当前服务及监听端口。
	Discover(context.Context) (domain.Snapshot, error)
}

// HistoryStore 读写并清理本机服务发现历史。
type HistoryStore interface {
	// Load 读取已保存的服务到监控端口映射。
	Load(context.Context) (map[string]int, error)
	// Save 替换已保存的服务历史。
	Save(context.Context, map[string]int) error
	// Clear 清空已保存的服务历史。
	Clear(context.Context) error
}

// Backend 定义应用用例可调用的单个监控后端操作。
type Backend interface {
	// Name 返回后端名称，用于错误上下文和报告。
	Name() string
	// Query 检查后端当前状态。
	Query(context.Context) error
	// Update 应用快照中新增的服务端口。
	Update(context.Context, domain.Snapshot, map[string]int) error
	// Clean 清理 Discovery 管理的后端资源。
	Clean(context.Context) error
	// Apply 将完整快照应用到后端。
	Apply(context.Context, domain.Snapshot) error
	// Delete 删除 Discovery 管理的后端资源。
	Delete(context.Context) error
}

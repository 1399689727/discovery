// 文件功能：定义本机服务发现及 exporter 检查的应用边界。
package discovery

import "discovery/internal/domain"

// Discoverer 从目标 Linux 主机生成一次规范化服务快照。
type Discoverer interface {
	Discover() (domain.Snapshot, error)
}

// ExporterChecker 只检查 exporter 状态，不隐式执行启动操作。
type ExporterChecker interface {
	Check() error
}

// 文件功能：定义监控后端用例所需的窄接口，隔离 N9E 与 Telegraf 实现。
package backend

import "discovery/internal/domain"

// Backend 描述一个可独立查询、更新、清理和删除的监控后端。
type Backend interface {
	Name() string
	Query() error
	Update(domain.Snapshot, map[string]int) error
	Clean() error
	Apply(domain.Snapshot) error
	Delete() error
}

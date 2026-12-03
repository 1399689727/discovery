// 文件功能：编排 query、update、update_force 和 delete 命令流程。
package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"discovery/internal/backend"
	"discovery/internal/discovery"
	"discovery/internal/domain"
	"discovery/internal/history"
)

// Reporter 提供诊断日志和用户通知能力。
type Reporter interface {
	Info(message string)
	Error(message string)
	Notify(message string) error
}

// ExporterManager 明确区分只检查和更新命令触发的修复。
type ExporterManager interface {
	Check(domain.Snapshot) error
	EnsureRunning(domain.Snapshot) (domain.Snapshot, error)
}

// Runner 保存命令执行需要的所有依赖。
type Runner struct {
	Discoverer discovery.Discoverer
	History    history.Store
	Exporter   ExporterManager
	Backends   []backend.Backend
	Reporter   Reporter
}

// Run 按规格执行单条命令并返回配置、发现、历史或 force 清理错误。
func (r Runner) Run(command string) error {
	switch command {
	case "query":
		return r.query()
	case "update":
		return r.update(false)
	case "update_force":
		return r.update(true)
	case "delete":
		return r.delete()
	default:
		return fmt.Errorf("unsupported command %q", command)
	}
}

// query 发现服务、读取历史并只检查 exporter 和后端状态。
func (r Runner) query() error {
	snapshot, err := r.discover()
	if err != nil {
		return err
	}
	if r.Exporter != nil {
		if err := r.Exporter.Check(snapshot); err != nil {
			r.report("Kafka exporter check", err)
		}
	}
	historical, err := r.History.Load()
	if err != nil {
		return err
	}
	r.reportDifference(snapshot, historical)
	for _, target := range r.Backends {
		if err := target.Query(); err != nil {
			r.report(target.Name()+" query", err)
		}
	}
	return nil
}

// update 保存历史后按后端顺序应用增量或完整快照。
func (r Runner) update(force bool) error {
	snapshot, err := r.discover()
	if err != nil {
		return err
	}
	if r.Exporter != nil {
		snapshot, err = r.Exporter.EnsureRunning(snapshot)
		if err != nil {
			return err
		}
	}
	current := snapshotPorts(snapshot)
	previous := map[string]int{}
	if !force {
		previous, err = r.History.Load()
		if err != nil {
			return err
		}
	}
	delta := make(map[string]int, len(current))
	for id, port := range current {
		if _, exists := previous[id]; !exists || force {
			delta[id] = port
		}
	}
	if force {
		if err := r.History.Save(current); err != nil {
			return err
		}
		return r.updateForceBackends(snapshot)
	}
	for id, port := range delta {
		previous[id] = port
	}
	if err := r.History.Save(previous); err != nil {
		return err
	}
	for _, target := range r.Backends {
		if err := target.Update(snapshot, delta); err != nil {
			r.report(target.Name()+" update", err)
		}
	}
	return nil
}

// updateForceBackends 对每个后端先清理，清理失败则跳过该后端应用并汇总错误。
func (r Runner) updateForceBackends(snapshot domain.Snapshot) error {
	var cleanupErrors []error
	for _, target := range r.Backends {
		if err := target.Clean(); err != nil {
			wrapped := fmt.Errorf("%s cleanup: %w", target.Name(), err)
			cleanupErrors = append(cleanupErrors, wrapped)
			r.report(target.Name()+" cleanup", err)
			continue
		}
		if err := target.Apply(snapshot); err != nil {
			r.report(target.Name()+" update_force apply", err)
		}
	}
	if len(cleanupErrors) == 0 {
		return nil
	}
	messages := make([]string, 0, len(cleanupErrors))
	for _, err := range cleanupErrors {
		messages = append(messages, err.Error())
	}
	return errors.New(strings.Join(messages, "; "))
}

// delete 清理已启用后端，再清空本地服务历史。
func (r Runner) delete() error {
	for _, target := range r.Backends {
		if err := target.Delete(); err != nil {
			r.report(target.Name()+" delete", err)
		}
	}
	return r.History.Clear()
}

// discover 执行单次发现并填充每项服务的监控端口。
func (r Runner) discover() (domain.Snapshot, error) {
	if r.Discoverer == nil {
		return nil, fmt.Errorf("service discoverer is not configured")
	}
	snapshot, err := r.Discoverer.Discover()
	if err != nil {
		return nil, err
	}
	for id, service := range snapshot {
		if service.MonitorPort == 0 {
			port, err := domain.SelectMonitorPort(service.Name, service.Ports)
			if err != nil {
				return nil, fmt.Errorf("select monitor port for %s: %w", id, err)
			}
			service.MonitorPort = port
			snapshot[id] = service
		}
	}
	return snapshot, nil
}

// reportDifference 以稳定顺序记录当前未出现在历史中的服务。
func (r Runner) reportDifference(snapshot domain.Snapshot, historical map[string]int) {
	ids := make([]string, 0, len(snapshot))
	for id := range snapshot {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if r.Reporter == nil {
			continue
		}
		service := snapshot[id]
		label := "old"
		if _, ok := historical[id]; !ok {
			label = "new"
		}
		r.Reporter.Info(fmt.Sprintf("%-5d(%s) %-30s", service.MonitorPort, label, id))
	}
}

// report 记录后端错误并通知，通知失败不会替换原始错误。
func (r Runner) report(stage string, err error) {
	if r.Reporter == nil {
		return
	}
	message := fmt.Sprintf("%s failed: %v", stage, err)
	r.Reporter.Error(message)
	if notifyErr := r.Reporter.Notify(message); notifyErr != nil {
		r.Reporter.Error(fmt.Sprintf("notify after %s failure: %v", stage, notifyErr))
	}
}

// snapshotPorts 转换发现快照为与历史 JSON 兼容的服务到端口映射。
func snapshotPorts(snapshot domain.Snapshot) map[string]int {
	result := make(map[string]int, len(snapshot))
	for id, service := range snapshot {
		result[id] = service.MonitorPort
	}
	return result
}

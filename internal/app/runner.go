// 文件功能：编排 query、update、update_force 和 delete 命令流程。
package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"discovery/internal/app/ports"
	"discovery/internal/domain"
)

// Runner 保存命令执行需要的所有依赖。
type Runner struct {
	// Discoverer 必须配置 query、update 和 update_force。
	Discoverer ports.Discoverer
	// History 必须配置所有需要读写或清理历史的命令。
	History ports.HistoryStore
	// Exporter 可选；配置后仅 update 和 update_force 会尝试修复 exporter。
	Exporter ports.ExporterManager
	// Backends 可为空；非空时保持调用方提供的执行顺序。
	Backends []ports.Backend
	// Reporter 可选；缺省时错误仍按命令规则返回或继续。
	Reporter ports.Reporter
}

// Run 按规格执行单条命令并返回配置、发现、历史或强制更新错误。
func (r Runner) Run(ctx context.Context, command Command) error {
	if ctx == nil {
		return errors.New("context is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.validateDependencies(command); err != nil {
		return err
	}
	switch command {
	case CommandQuery:
		return r.query(ctx)
	case CommandUpdate:
		return r.update(ctx)
	case CommandUpdateForce:
		return r.updateForce(ctx)
	case CommandDelete:
		return r.delete(ctx)
	default:
		return fmt.Errorf("unsupported command %q", command)
	}
}

// query 发现服务、读取历史并只检查 exporter 和后端状态。
func (r Runner) query(ctx context.Context) error {
	snapshot, err := r.discover(ctx)
	if err != nil {
		return contextError(ctx, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.Exporter != nil {
		if err := r.Exporter.Check(ctx, snapshot); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if reportErr := r.report(ctx, "Kafka exporter check", err); reportErr != nil {
				return reportErr
			}
		}
	}
	historical, err := r.History.Load(ctx)
	if err != nil {
		return contextError(ctx, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.reportDifference(snapshot, historical)
	for _, target := range r.Backends {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := target.Query(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if reportErr := r.report(ctx, target.Name()+" query", err); reportErr != nil {
				return reportErr
			}
		}
	}
	return nil
}

// update 按后端顺序应用增量，全部成功后才提交历史。
func (r Runner) update(ctx context.Context) error {
	snapshot, err := r.prepareUpdateSnapshot(ctx)
	if err != nil {
		return contextError(ctx, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	current := snapshotPorts(snapshot)
	previous, err := r.History.Load(ctx)
	if err != nil {
		return contextError(ctx, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	delta := make(map[string]int, len(current))
	for id, port := range current {
		if _, exists := previous[id]; !exists {
			delta[id] = port
		}
	}
	backendFailed := false
	for _, target := range r.Backends {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := target.Update(ctx, snapshot, delta); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if reportErr := r.report(ctx, target.Name()+" update", err); reportErr != nil {
				return reportErr
			}
			backendFailed = true
		}
	}
	if backendFailed {
		return nil
	}
	for id, port := range delta {
		previous[id] = port
	}
	if err := r.History.Save(ctx, previous); err != nil {
		return contextError(ctx, err)
	}
	return nil
}

// updateForce 重建历史并逐个清理、重建启用的后端。
func (r Runner) updateForce(ctx context.Context) error {
	snapshot, err := r.prepareUpdateSnapshot(ctx)
	if err != nil {
		return contextError(ctx, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.updateForceBackends(ctx, snapshot); err != nil {
		return err
	}
	if err := r.History.Save(ctx, snapshotPorts(snapshot)); err != nil {
		return contextError(ctx, err)
	}
	return nil
}

// prepareUpdateSnapshot 发现一次服务快照，并按需确保 exporter 已运行。
func (r Runner) prepareUpdateSnapshot(ctx context.Context) (domain.Snapshot, error) {
	snapshot, err := r.discover(ctx)
	if err != nil {
		return nil, err
	}
	if r.Exporter == nil {
		return snapshot, nil
	}
	snapshot, err = r.Exporter.EnsureRunning(ctx, snapshot)
	if err != nil {
		return nil, fmt.Errorf("ensure exporter is running: %w", err)
	}
	return snapshot, nil
}

// updateForceBackends 对每个后端先清理再应用，并汇总所有阶段的错误。
func (r Runner) updateForceBackends(ctx context.Context, snapshot domain.Snapshot) error {
	var operationErrors []error
	for _, target := range r.Backends {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := target.Clean(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			wrapped := fmt.Errorf("%s cleanup: %w", target.Name(), err)
			operationErrors = append(operationErrors, wrapped)
			if reportErr := r.report(ctx, target.Name()+" cleanup", err); reportErr != nil {
				return reportErr
			}
			continue
		}
		if err := target.Apply(ctx, snapshot); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if reportErr := r.report(ctx, target.Name()+" update_force apply", err); reportErr != nil {
				return reportErr
			}
			operationErrors = append(operationErrors, fmt.Errorf("%s apply: %w", target.Name(), err))
		}
	}
	if len(operationErrors) == 0 {
		return nil
	}
	messages := make([]string, 0, len(operationErrors))
	for _, err := range operationErrors {
		messages = append(messages, err.Error())
	}
	return forceUpdateError{errors: operationErrors, messages: strings.Join(messages, "; ")}
}

// delete 清理已启用后端，再清空本地服务历史。
func (r Runner) delete(ctx context.Context) error {
	for _, target := range r.Backends {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := target.Delete(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if reportErr := r.report(ctx, target.Name()+" delete", err); reportErr != nil {
				return reportErr
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return contextError(ctx, r.History.Clear(ctx))
}

// discover 执行单次发现并填充每项服务的监控端口。
func (r Runner) discover(ctx context.Context) (domain.Snapshot, error) {
	if r.Discoverer == nil {
		return nil, fmt.Errorf("service discoverer is not configured")
	}
	snapshot, err := r.Discoverer.Discover(ctx)
	if err != nil {
		return nil, contextError(ctx, err)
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

// contextError 在调用取消时优先返回 context 错误，否则保留依赖的原始错误。
func contextError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// validateDependencies 在命令产生副作用前检查必需的发现器和历史存储。
func (r Runner) validateDependencies(command Command) error {
	switch command {
	case CommandQuery, CommandUpdate, CommandUpdateForce:
		if r.Discoverer == nil {
			return errors.New("service discoverer is not configured")
		}
	}
	switch command {
	case CommandQuery, CommandUpdate, CommandUpdateForce, CommandDelete:
		if r.History == nil {
			return errors.New("history store is not configured")
		}
	}
	return nil
}

// forceUpdateError 汇总强制更新各阶段错误，并保留 errors.Is 判断能力。
type forceUpdateError struct {
	errors   []error
	messages string
}

// Error 返回强制更新失败阶段的上下文。
func (e forceUpdateError) Error() string { return e.messages }

// Is 检查汇总的任一清理错误是否匹配目标错误。
func (e forceUpdateError) Is(target error) bool {
	for _, err := range e.errors {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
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
func (r Runner) report(ctx context.Context, stage string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if r.Reporter == nil {
		return nil
	}
	message := fmt.Sprintf("%s failed: %v", stage, err)
	r.Reporter.Error(message)
	if notifyErr := r.Reporter.Notify(ctx, message); notifyErr != nil {
		r.Reporter.Error(fmt.Sprintf("notify after %s failure: %v", stage, notifyErr))
	}
	return ctx.Err()
}

// snapshotPorts 转换发现快照为与历史 JSON 兼容的服务到端口映射。
func snapshotPorts(snapshot domain.Snapshot) map[string]int {
	result := make(map[string]int, len(snapshot))
	for id, service := range snapshot {
		result[id] = service.MonitorPort
	}
	return result
}

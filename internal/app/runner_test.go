// 文件功能：验证命令编排的发现次数、历史策略和后端失败隔离。
package app

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"discovery/internal/app/ports"
	"discovery/internal/domain"
)

type fakeDiscoverer struct {
	calls    int
	snapshot domain.Snapshot
	cancel   context.CancelFunc
}

// Discover 返回固定服务快照并记录扫描次数。
func (f *fakeDiscoverer) Discover(context.Context) (domain.Snapshot, error) {
	f.calls++
	if f.cancel != nil {
		f.cancel()
	}
	return f.snapshot, nil
}

type fakeHistory struct {
	entries   map[string]int
	loadCalls int
}

// Load 返回复制后的历史，避免测试调用方共享底层 map。
func (f *fakeHistory) Load(context.Context) (map[string]int, error) {
	f.loadCalls++
	result := map[string]int{}
	for key, value := range f.entries {
		result[key] = value
	}
	return result, nil
}

// Save 持久化替身收到的完整历史快照。
func (f *fakeHistory) Save(_ context.Context, entries map[string]int) error {
	f.entries = map[string]int{}
	for key, value := range entries {
		f.entries[key] = value
	}
	return nil
}

// Clear 将替身中的历史设为空 map。
func (f *fakeHistory) Clear(context.Context) error { f.entries = map[string]int{}; return nil }

type fakeExporter struct {
	checks       int
	starts       int
	checkErr     error
	updatedEntry domain.Service
}

// Check 记录只读 exporter 检查调用并返回预设结果。
func (f *fakeExporter) Check(context.Context, domain.Snapshot) error {
	f.checks++
	return f.checkErr
}

// EnsureRunning 记录修复调用并将预设 exporter 服务添加到快照副本。
func (f *fakeExporter) EnsureRunning(_ context.Context, snapshot domain.Snapshot) (domain.Snapshot, error) {
	f.starts++
	result := domain.Snapshot{}
	for id, service := range snapshot {
		result[id] = service
	}
	if f.updatedEntry.ID != "" {
		result[f.updatedEntry.ID] = f.updatedEntry
	}
	return result, nil
}

type fakeBackend struct {
	name      string
	queryErr  error
	updateErr error
	cleanErr  error
	applyErr  error
	deleteErr error
	calls     []string
	updated   map[string]int
	services  domain.Snapshot
}

// Name 返回 fake 后端名称。
func (f *fakeBackend) Name() string { return f.name }

// Query 记录查询调用。
func (f *fakeBackend) Query(context.Context) error {
	f.calls = append(f.calls, "query")
	return f.queryErr
}

// Update 记录增量更新及其输入。
func (f *fakeBackend) Update(_ context.Context, snapshot domain.Snapshot, delta map[string]int) error {
	f.calls = append(f.calls, "update")
	f.updated = delta
	f.services = snapshot
	return f.updateErr
}

// Clean 记录 force 清理调用。
func (f *fakeBackend) Clean(context.Context) error {
	f.calls = append(f.calls, "clean")
	return f.cleanErr
}

// Apply 记录 force 完整应用调用。
func (f *fakeBackend) Apply(context.Context, domain.Snapshot) error {
	f.calls = append(f.calls, "apply")
	return f.applyErr
}

// Delete 记录删除调用。
func (f *fakeBackend) Delete(context.Context) error {
	f.calls = append(f.calls, "delete")
	return f.deleteErr
}

type fakeReporter struct {
	infos         []string
	errors        []string
	notifications []string
	notifyErr     error
}

// Info 保存一般运行日志内容。
func (f *fakeReporter) Info(message string) { f.infos = append(f.infos, message) }

// Error 保存错误日志内容。
func (f *fakeReporter) Error(message string) { f.errors = append(f.errors, message) }

// Notify 保存通知内容并返回测试指定的结果。
func (f *fakeReporter) Notify(_ context.Context, message string) error {
	f.notifications = append(f.notifications, message)
	return f.notifyErr
}

// TestQueryUsesSingleSnapshotAndContinuesAfterBackendFailure 验证 query 单次扫描且后端失败不阻断后续后端。
func TestQueryUsesSingleSnapshotAndContinuesAfterBackendFailure(t *testing.T) {
	discoverer := &fakeDiscoverer{snapshot: domain.Snapshot{"1:::mysqld": {ID: "1:::mysqld", PID: 1, Name: "mysqld", Ports: []int{3306}, MonitorPort: 3306}}}
	history := &fakeHistory{entries: map[string]int{}}
	first := &fakeBackend{name: "n9e", queryErr: errors.New("offline")}
	second := &fakeBackend{name: "telegraf"}
	reporter := &fakeReporter{}
	exporter := &fakeExporter{checkErr: errors.New("not running")}
	runner := Runner{Discoverer: discoverer, History: history, Exporter: exporter, Backends: []ports.Backend{first, second}, Reporter: reporter}
	if err := runner.Run(context.Background(), "query"); err != nil {
		t.Fatalf("Run(query): %v", err)
	}
	if discoverer.calls != 1 || !reflect.DeepEqual(first.calls, []string{"query"}) || !reflect.DeepEqual(second.calls, []string{"query"}) {
		t.Fatalf("unexpected call path: scans=%d first=%v second=%v", discoverer.calls, first.calls, second.calls)
	}
	if len(reporter.errors) != 2 || len(reporter.infos) != 1 || len(reporter.notifications) != 2 || len(history.entries) != 0 || exporter.checks != 1 || exporter.starts != 0 {
		t.Fatalf("unexpected diagnostics/history: reporter=%+v history=%v", reporter, history.entries)
	}
}

// TestUpdateStartsExporterAndSharesExtendedSnapshot 验证更新才修复 exporter 并把同一结果交给后端。
func TestUpdateStartsExporterAndSharesExtendedSnapshot(t *testing.T) {
	kafka := domain.Service{ID: "1:::kafka", PID: 1, Name: "kafka", Ports: []int{9092}, MonitorPort: 9092}
	exporterService := domain.Service{ID: "2:::kafka_exporter", PID: 2, Name: "kafka_exporter", Ports: []int{3002}, MonitorPort: 3002}
	discoverer := &fakeDiscoverer{snapshot: domain.Snapshot{kafka.ID: kafka}}
	exporter := &fakeExporter{updatedEntry: exporterService}
	telegrafBackend := &fakeBackend{name: "telegraf"}
	history := &fakeHistory{entries: map[string]int{}}
	runner := Runner{Discoverer: discoverer, History: history, Exporter: exporter, Backends: []ports.Backend{telegrafBackend}}
	if err := runner.Run(context.Background(), "update"); err != nil {
		t.Fatalf("Run(update): %v", err)
	}
	if exporter.checks != 0 || exporter.starts != 1 {
		t.Fatalf("exporter calls: checks=%d starts=%d", exporter.checks, exporter.starts)
	}
	if _, ok := telegrafBackend.services[exporterService.ID]; !ok {
		t.Fatalf("backend did not receive repaired exporter service: %#v", telegrafBackend.services)
	}
	if history.entries[exporterService.ID] != exporterService.MonitorPort {
		t.Fatalf("exporter history was not saved: %#v", history.entries)
	}
}

// TestUpdateRetriesDeltaAfterBackendFailure 验证失败时保留旧历史并在下次更新重试增量。
func TestUpdateRetriesDeltaAfterBackendFailure(t *testing.T) {
	discoverer := &fakeDiscoverer{snapshot: domain.Snapshot{"1:::mysqld": {ID: "1:::mysqld", PID: 1, Name: "mysqld", Ports: []int{3306}, MonitorPort: 3306}}}
	history := &fakeHistory{entries: map[string]int{"old:::redis-server": 6379}}
	n9eBackend := &fakeBackend{name: "n9e", updateErr: errors.New("failed")}
	reporter := &fakeReporter{}
	runner := Runner{Discoverer: discoverer, History: history, Backends: []ports.Backend{n9eBackend}, Reporter: reporter}
	if err := runner.Run(context.Background(), "update"); err != nil {
		t.Fatalf("Run(update): %v", err)
	}
	oldHistory := map[string]int{"old:::redis-server": 6379}
	wantDelta := map[string]int{"1:::mysqld": 3306}
	if !reflect.DeepEqual(history.entries, oldHistory) || !reflect.DeepEqual(n9eBackend.updated, wantDelta) {
		t.Fatalf("history=%v delta=%v; failed backend must not advance history", history.entries, n9eBackend.updated)
	}
	if len(reporter.notifications) != 1 {
		t.Fatalf("expected one backend notification, got %v", reporter.notifications)
	}
	n9eBackend.updateErr = nil
	if err := runner.Run(context.Background(), "update"); err != nil {
		t.Fatalf("retry Run(update): %v", err)
	}
	wantHistory := map[string]int{"old:::redis-server": 6379, "1:::mysqld": 3306}
	if !reflect.DeepEqual(n9eBackend.updated, wantDelta) || !reflect.DeepEqual(history.entries, wantHistory) {
		t.Fatalf("retry delta=%v history=%v, want delta=%v history=%v", n9eBackend.updated, history.entries, wantDelta, wantHistory)
	}
}

// TestUpdateForceCleanupFailureSkipsBackendAndContinues 验证清理失败跳过本后端应用并继续其他后端。
func TestUpdateForceCleanupFailureSkipsBackendAndContinues(t *testing.T) {
	discoverer := &fakeDiscoverer{snapshot: domain.Snapshot{"1:::mysqld": {ID: "1:::mysqld", PID: 1, Name: "mysqld", Ports: []int{3306}, MonitorPort: 3306}}}
	first := &fakeBackend{name: "n9e", cleanErr: errors.New("cannot clean")}
	second := &fakeBackend{name: "telegraf"}
	reporter := &fakeReporter{notifyErr: errors.New("notification unavailable")}
	history := &fakeHistory{entries: map[string]int{"old:::redis-server": 6379}}
	runner := Runner{Discoverer: discoverer, History: history, Backends: []ports.Backend{first, second}, Reporter: reporter}
	if err := runner.Run(context.Background(), "update_force"); err == nil || !strings.Contains(err.Error(), "n9e cleanup: cannot clean") || strings.Contains(err.Error(), "notification unavailable") {
		t.Fatal("expected cleanup failure to fail update_force")
	}
	if !reflect.DeepEqual(first.calls, []string{"clean"}) || !reflect.DeepEqual(second.calls, []string{"clean", "apply"}) {
		t.Fatalf("unexpected backend calls: first=%v second=%v", first.calls, second.calls)
	}
	if !reflect.DeepEqual(history.entries, map[string]int{"old:::redis-server": 6379}) {
		t.Fatalf("cleanup failure committed force history: %v", history.entries)
	}
}

// TestUpdateForceApplyFailureKeepsHistoryAndReturnsError 验证应用失败时继续其他后端且不提交历史。
func TestUpdateForceApplyFailureKeepsHistoryAndReturnsError(t *testing.T) {
	discoverer := &fakeDiscoverer{snapshot: domain.Snapshot{"1:::mysqld": {ID: "1:::mysqld", PID: 1, Name: "mysqld", Ports: []int{3306}, MonitorPort: 3306}}}
	first := &fakeBackend{name: "n9e", applyErr: errors.New("apply failed")}
	second := &fakeBackend{name: "telegraf"}
	reporter := &fakeReporter{}
	history := &fakeHistory{entries: map[string]int{"old:::redis-server": 6379}}
	runner := Runner{Discoverer: discoverer, History: history, Backends: []ports.Backend{first, second}, Reporter: reporter}
	if err := runner.Run(context.Background(), "update_force"); err == nil || !strings.Contains(err.Error(), "n9e apply: apply failed") {
		t.Fatalf("Run(update_force) error = %v, want apply failure", err)
	}
	if !reflect.DeepEqual(first.calls, []string{"clean", "apply"}) || !reflect.DeepEqual(second.calls, []string{"clean", "apply"}) {
		t.Fatalf("unexpected backend calls: first=%v second=%v", first.calls, second.calls)
	}
	if len(reporter.notifications) != 1 {
		t.Fatalf("expected notification for failed apply, got %v", reporter.notifications)
	}
	if !reflect.DeepEqual(history.entries, map[string]int{"old:::redis-server": 6379}) {
		t.Fatalf("failed force update committed history: %v", history.entries)
	}
	first.applyErr = nil
	if err := runner.Run(context.Background(), "update_force"); err != nil {
		t.Fatalf("retry Run(update_force): %v", err)
	}
	if !reflect.DeepEqual(history.entries, map[string]int{"1:::mysqld": 3306}) {
		t.Fatalf("successful force retry did not commit history: %v", history.entries)
	}
}

// TestRunRejectsMissingRequiredDependenciesBeforeSideEffects 验证缺少必需依赖时不会开始命令副作用。
func TestRunRejectsMissingRequiredDependenciesBeforeSideEffects(t *testing.T) {
	tests := []struct {
		command Command
		want    string
	}{
		{command: CommandQuery, want: "service discoverer"},
		{command: CommandUpdate, want: "service discoverer"},
		{command: CommandUpdateForce, want: "service discoverer"},
		{command: CommandDelete, want: "history store"},
	}
	for _, test := range tests {
		t.Run(string(test.command), func(t *testing.T) {
			err := (Runner{}).Run(context.Background(), test.command)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Run(%s) error = %v, want missing %q", test.command, err, test.want)
			}
		})
	}
}

// TestUpdateForceCleanupErrorsPreserveCauses 验证多个清理错误均出现在结果中并保留 errors.Is 语义。
func TestUpdateForceErrorsPreserveCauses(t *testing.T) {
	firstErr := errors.New("n9e unavailable")
	secondErr := errors.New("telegraf unavailable")
	first := &fakeBackend{name: "n9e", cleanErr: firstErr}
	second := &fakeBackend{name: "telegraf", cleanErr: secondErr}
	runner := Runner{
		Discoverer: &fakeDiscoverer{snapshot: domain.Snapshot{}},
		History:    &fakeHistory{entries: map[string]int{}},
		Backends:   []ports.Backend{first, second},
	}
	err := runner.Run(context.Background(), CommandUpdateForce)
	if err == nil || !strings.Contains(err.Error(), "n9e cleanup: n9e unavailable") || !strings.Contains(err.Error(), "telegraf cleanup: telegraf unavailable") {
		t.Fatalf("Run(update_force) error = %v, want both cleanup causes", err)
	}
	if !errors.Is(err, firstErr) || !errors.Is(err, secondErr) {
		t.Fatalf("Run(update_force) error %v does not preserve both causes", err)
	}
	if !reflect.DeepEqual(first.calls, []string{"clean"}) || !reflect.DeepEqual(second.calls, []string{"clean"}) {
		t.Fatalf("cleanup did not continue across backends: first=%v second=%v", first.calls, second.calls)
	}
}

// TestRunStopsAfterContextCancellation 验证依赖取消 context 后 Runner 不再调用历史存储或后端。
func TestRunStopsAfterContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	discoverer := &fakeDiscoverer{snapshot: domain.Snapshot{}, cancel: cancel}
	history := &fakeHistory{entries: map[string]int{}}
	backend := &fakeBackend{name: "n9e"}
	runner := Runner{Discoverer: discoverer, History: history, Backends: []ports.Backend{backend}}
	if err := runner.Run(ctx, CommandQuery); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run(query) error = %v, want context.Canceled", err)
	}
	if history.loadCalls != 0 || len(backend.calls) != 0 {
		t.Fatalf("Runner continued after cancellation: history loads=%d backend calls=%v", history.loadCalls, backend.calls)
	}
}

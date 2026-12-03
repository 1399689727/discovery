// 文件功能：验证 systemd 管理器只使用固定参数调用命令执行器。
package linux

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type fakeCommandExecutor struct {
	calls [][]string
	err   error
}

// Run 记录程序与参数，并返回测试指定的命令结果。
func (f *fakeCommandExecutor) Run(_ context.Context, name string, args ...string) error {
	f.calls = append(f.calls, append([]string{name}, args...))
	return f.err
}

// TestSystemdManagerUsesArgumentBoundaries 验证状态查询和重启不拼接 shell 命令。
func TestSystemdManagerUsesArgumentBoundaries(t *testing.T) {
	executor := &fakeCommandExecutor{}
	manager := SystemdManager{Executor: executor, Binary: "/usr/bin/systemctl"}
	active, err := manager.IsActive(context.Background(), "telegraf.service")
	if err != nil || !active {
		t.Fatalf("IsActive() = %v, %v", active, err)
	}
	if err := manager.Restart(context.Background(), "telegraf.service"); err != nil {
		t.Fatalf("Restart(): %v", err)
	}
	want := [][]string{{"/usr/bin/systemctl", "is-active", "--quiet", "telegraf.service"}, {"/usr/bin/systemctl", "restart", "telegraf.service"}}
	if !reflect.DeepEqual(executor.calls, want) {
		t.Fatalf("commands = %v, want %v", executor.calls, want)
	}
}

// TestSystemdManagerRejectsUntrustedUnit 验证 unit 不能通过名称注入额外命令参数。
func TestSystemdManagerRejectsUntrustedUnit(t *testing.T) {
	executor := &fakeCommandExecutor{}
	manager := SystemdManager{Executor: executor}
	if err := manager.Restart(context.Background(), "--no-block telegraf"); err == nil {
		t.Fatal("expected invalid unit name to fail")
	}
	if len(executor.calls) != 0 {
		t.Fatalf("invalid unit executed commands: %v", executor.calls)
	}
}

// TestSystemdManagerPropagatesRestartFailure 验证 systemd 重启失败不会被吞掉。
func TestSystemdManagerPropagatesRestartFailure(t *testing.T) {
	executor := &fakeCommandExecutor{err: errors.New("systemctl failed")}
	manager := SystemdManager{Executor: executor}
	if err := manager.Restart(context.Background(), "telegraf.service"); err == nil {
		t.Fatal("expected restart error")
	}
}

// 文件功能：封装 systemd 服务状态检查与重启，避免业务代码直接执行系统命令。
package linux

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// CommandExecutor 定义受控执行外部命令的边界。
type CommandExecutor interface {
	Run(context.Context, string, ...string) error
}

// ExecExecutor 使用 os/exec 执行指定程序及参数，不经过 shell。
type ExecExecutor struct{}

// Run 执行命令并在失败时附上程序名和错误上下文。
func (ExecExecutor) Run(ctx context.Context, name string, args ...string) error {
	command := exec.CommandContext(ctx, name, args...)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("run %s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return nil
}

// ServiceManager 定义 Linux systemd 服务的状态查询与重启能力。
type ServiceManager interface {
	IsActive(context.Context, string) (bool, error)
	Restart(context.Context, string) error
}

// SystemdManager 通过 systemctl 管理服务。
type SystemdManager struct {
	Executor CommandExecutor
	Binary   string
}

// IsActive 查询指定 systemd unit 是否处于 active 状态。
func (m SystemdManager) IsActive(ctx context.Context, unit string) (bool, error) {
	if err := validateUnit(unit); err != nil {
		return false, err
	}
	executor := m.Executor
	if executor == nil {
		executor = ExecExecutor{}
	}
	binary := m.Binary
	if binary == "" {
		binary = "systemctl"
	}
	if err := executor.Run(ctx, binary, "is-active", "--quiet", unit); err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) && exitError.ExitCode() == 3 {
			return false, nil
		}
		return false, fmt.Errorf("check systemd unit %q: %w", unit, err)
	}
	return true, nil
}

// Restart 重启指定 systemd unit。
func (m SystemdManager) Restart(ctx context.Context, unit string) error {
	if err := validateUnit(unit); err != nil {
		return err
	}
	executor := m.Executor
	if executor == nil {
		executor = ExecExecutor{}
	}
	binary := m.Binary
	if binary == "" {
		binary = "systemctl"
	}
	if err := executor.Run(ctx, binary, "restart", unit); err != nil {
		return fmt.Errorf("restart systemd unit %q: %w", unit, err)
	}
	return nil
}

// validateUnit 拒绝空值及包含选项前缀的 unit 名称。
func validateUnit(unit string) error {
	if strings.TrimSpace(unit) == "" || strings.HasPrefix(strings.TrimSpace(unit), "-") || strings.ContainsAny(unit, " \t\n") {
		return fmt.Errorf("invalid systemd unit name")
	}
	return nil
}

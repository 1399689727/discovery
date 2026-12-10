// 文件功能：通过配置的 Linux 命令和 /proc 采集服务进程及监听端口。
package linux

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"discovery/internal/config"
	"discovery/internal/domain"
)

// CommandRunner 隔离 shell 命令执行，方便使用固定样本验证解析流程。
type CommandRunner interface {
	Output(context.Context, string) ([]byte, error)
}

// ShellRunner 使用 /bin/sh -c 执行配置提供的采集命令。
type ShellRunner struct{}

// Output 执行命令并返回标准输出。
func (ShellRunner) Output(ctx context.Context, command string) ([]byte, error) {
	result, err := exec.CommandContext(ctx, "/bin/sh", "-c", command).Output()
	if err != nil {
		return nil, fmt.Errorf("run configured discovery command: %w", err)
	}
	return result, nil
}

// Collector 收集 Linux 上的 Java 与非 Java 服务。
type Collector struct {
	Config config.Config
	Runner CommandRunner
	ProcFS string
}

// Discover 执行两类端口扫描，按配置识别服务并计算监控端口。
func (c Collector) Discover(ctx context.Context) (domain.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	runner := c.Runner
	if runner == nil {
		runner = ShellRunner{}
	}
	procFS := c.ProcFS
	if procFS == "" {
		procFS = "/proc"
	}
	result := domain.Snapshot{}
	if err := c.collectNonJava(ctx, runner, procFS, result); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := c.collectJava(ctx, runner, result); err != nil {
		return nil, err
	}
	for id, service := range result {
		if service.MonitorPort == 0 {
			delete(result, id)
		}
	}
	return result, nil
}

// collectNonJava 按端口扫描输出及 /proc 进程名归并非 Java 服务。
func (c Collector) collectNonJava(ctx context.Context, runner CommandRunner, procFS string, result domain.Snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rows, err := runner.Output(ctx, c.Config.App.Netstat)
	if err != nil {
		return err
	}
	for _, row := range parsePortRows(string(rows)) {
		if err := ctx.Err(); err != nil {
			return err
		}
		service := row.Name
		if service == "beam.smp" || service == "erl" {
			matched, err := processContains(ctx, runner, row.PID, "-rabbit")
			if err != nil {
				return err
			}
			if !matched {
				continue
			}
			service = "beam.smp"
		} else {
			name, err := processName(procFS, row.PID)
			if err != nil {
				return err
			}
			service = name
		}
		if service != "" {
			addPort(result, row.PID, service, row.Port)
		}
	}
	return nil
}

// collectJava 按 JAVAFeature 特征匹配进程，并将其全部监听端口归并。
func (c Collector) collectJava(ctx context.Context, runner CommandRunner, result domain.Snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rows, err := runner.Output(ctx, c.Config.App.JavaNetstat)
	if err != nil {
		return err
	}
	byPID := map[int][]int{}
	for _, row := range parsePortRows(string(rows)) {
		byPID[row.PID] = append(byPID[row.PID], row.Port)
	}
	features, err := parseJavaFeatures(c.Config.App.JAVAFeature)
	if err != nil {
		return err
	}
	for pid, ports := range byPID {
		if err := ctx.Err(); err != nil {
			return err
		}
		for feature, service := range features {
			matched, err := processContains(ctx, runner, pid, feature)
			if err != nil {
				return err
			}
			if matched {
				for _, port := range ports {
					addPort(result, pid, service, port)
				}
			}
		}
	}
	return nil
}

type portRow struct {
	PID, Port int
	Name      string
}

// parsePortRows 解析形如 PID/进程名 端口 的配置命令输出行。
func parsePortRows(output string) []portRow {
	rows := []portRow{}
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		process := strings.SplitN(fields[0], "/", 2)
		if len(process) != 2 {
			continue
		}
		pid, errPID := strconv.Atoi(process[0])
		port, errPort := strconv.Atoi(fields[1])
		if errPID == nil && errPort == nil && pid > 0 && port > 0 {
			rows = append(rows, portRow{PID: pid, Port: port, Name: process[1]})
		}
	}
	return rows
}

// processContains 使用 ps 查询指定 PID 的命令行是否包含服务特征。
func processContains(ctx context.Context, runner CommandRunner, pid int, feature string) (bool, error) {
	output, err := runner.Output(ctx, fmt.Sprintf("ps -ef | grep -v grep | grep -w %d", pid))
	if err != nil {
		return false, fmt.Errorf("inspect process %d: %w", pid, err)
	}
	return strings.Contains(string(output), feature), nil
}

// processName 从 /proc/<pid>/status 读取内核记录的进程名。
func processName(procFS string, pid int) (string, error) {
	data, err := os.ReadFile(filepath.Join(procFS, strconv.Itoa(pid), "status"))
	if err != nil {
		return "", fmt.Errorf("read process %d status: %w", pid, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "Name:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "Name:")), nil
		}
	}
	return "", fmt.Errorf("process %d status has no Name field", pid)
}

// parseJavaFeatures 将 feature:service|... 配置解析为确定顺序的匹配项。
func parseJavaFeatures(raw string) (map[string]string, error) {
	result := map[string]string{}
	for _, item := range strings.Split(raw, "|") {
		if strings.TrimSpace(item) == "" {
			continue
		}
		parts := strings.SplitN(item, ":", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			return nil, fmt.Errorf("invalid JAVAFeature entry %q; expected feature:service", item)
		}
		result[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	return result, nil
}

// addPort 将端口合并到服务快照，并按领域规则更新监控端口。
func addPort(snapshot domain.Snapshot, pid int, name string, port int) {
	id := fmt.Sprintf("%d:::%s", pid, name)
	service := snapshot[id]
	service.ID, service.PID, service.Name = id, pid, name
	service.Ports = domain.NormalizePorts(append(service.Ports, port))
	if selected, err := domain.SelectMonitorPort(name, service.Ports); err == nil {
		service.MonitorPort = selected
	}
	snapshot[id] = service
}

// 文件功能：检查并按显式更新命令修复 Kafka exporter 进程。
package linux

import (
	"context"
	"fmt"
	"io"
	"net"
	"os/exec"
	"sort"
	"strconv"
	"time"

	"discovery/internal/domain"
)

const defaultKafkaExporterBinary = "/data0/scripts/install/kafka_exporter"

// ProcessStarter 定义启动后台进程的适配器边界。
type ProcessStarter interface {
	Start(context.Context, string, ...string) (int, error)
}

// ProcessStarterFunc 将函数适配为 ProcessStarter。
type ProcessStarterFunc func(context.Context, string, ...string) (int, error)

// Start 调用注入的启动函数并返回新进程 PID。
func (f ProcessStarterFunc) Start(ctx context.Context, name string, args ...string) (int, error) {
	return f(ctx, name, args...)
}

// KafkaExporter 管理由 Discovery 负责启动的 Kafka exporter。
type KafkaExporter struct {
	IP      string
	Binary  string
	Starter ProcessStarter
	Wait    func(time.Duration)
	Probe   func(context.Context, string, time.Duration) error
}

// Check 只检查快照中 Kafka 服务对应的 exporter 监听端口。
func (e KafkaExporter) Check(ctx context.Context, snapshot domain.Snapshot) error {
	for _, service := range kafkaServices(snapshot) {
		port, err := exporterPort(service.MonitorPort)
		if err != nil {
			return err
		}
		if err := e.probe(ctx, port); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("Kafka exporter on port %d is not running", port)
		}
	}
	return nil
}

// EnsureRunning 在显式更新命令中启动缺失的 exporter 并将其加入同次快照。
func (e KafkaExporter) EnsureRunning(ctx context.Context, snapshot domain.Snapshot) (domain.Snapshot, error) {
	result := make(domain.Snapshot, len(snapshot)+1)
	for id, service := range snapshot {
		result[id] = service
	}
	for _, service := range kafkaServices(snapshot) {
		port, err := exporterPort(service.MonitorPort)
		if err != nil {
			return nil, err
		}
		if err := e.probe(ctx, port); err == nil {
			continue
		} else if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		starter := e.Starter
		if starter == nil {
			starter = ProcessStarterFunc(startProcess)
		}
		binary := e.Binary
		if binary == "" {
			binary = defaultKafkaExporterBinary
		}
		kafkaAddress := net.JoinHostPort(e.IP, strconv.Itoa(service.MonitorPort))
		pid, err := starter.Start(ctx, binary, "--kafka.server="+kafkaAddress, "--web.listen-address=:"+strconv.Itoa(port))
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("start Kafka exporter for %s failed: %w", service.ID, err)
		}
		var probeErr error
		for attempt := 0; attempt < 5; attempt++ {
			if attempt > 0 {
				if err := waitContext(ctx, e.Wait, time.Second); err != nil {
					return nil, err
				}
			}
			if probeErr = e.probe(ctx, port); probeErr == nil {
				break
			}
		}
		if probeErr != nil {
			return nil, fmt.Errorf("Kafka exporter for %s did not start listening", service.ID)
		}
		id := fmt.Sprintf("%d:::kafka_exporter", pid)
		result[id] = domain.Service{ID: id, PID: pid, Name: "kafka_exporter", Ports: []int{port}, MonitorPort: port}
	}
	return result, nil
}

// probe 通过 TCP 连接检测 exporter 端口，失败后间隔三秒只重试一次。
func (e KafkaExporter) probe(ctx context.Context, port int) error {
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	probe := e.Probe
	if probe == nil {
		probe = func(ctx context.Context, address string, timeout time.Duration) error {
			dialer := net.Dialer{Timeout: timeout}
			connection, err := dialer.DialContext(ctx, "tcp", address)
			if err != nil {
				return err
			}
			return connection.Close()
		}
	}
	if err := probe(ctx, address, time.Second); err == nil {
		return nil
	} else {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := waitContext(ctx, e.Wait, 3*time.Second); err != nil {
			return err
		}
		return probe(ctx, address, time.Second)
	}
}

// waitContext 等待指定时间，并允许调用方取消 exporter 的轮询过程。
func waitContext(ctx context.Context, injected func(time.Duration), delay time.Duration) error {
	if injected != nil {
		injected(delay)
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// kafkaServices 按 ID 排序提取 Kafka 服务，确保检查和启动顺序稳定。
func kafkaServices(snapshot domain.Snapshot) []domain.Service {
	ids := make([]string, 0)
	for id, service := range snapshot {
		if service.Name == "kafka" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	services := make([]domain.Service, 0, len(ids))
	for _, id := range ids {
		services = append(services, snapshot[id])
	}
	return services
}

// exporterPort 将 Kafka 服务端口映射为兼容旧实现的 exporter 端口。
func exporterPort(kafkaPort int) (int, error) {
	switch {
	case kafkaPort >= 19092 && kafkaPort <= 19099:
		return 3002 + kafkaPort - 19092, nil
	case kafkaPort >= 9092 && kafkaPort <= 9099:
		return 3002 + kafkaPort - 9092, nil
	default:
		return 0, fmt.Errorf("Kafka port is outside supported exporter ranges")
	}
}

// startProcess 使用参数数组启动后台 exporter，不经 shell 解析命令字符串。
func startProcess(ctx context.Context, name string, args ...string) (int, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Stdout = io.Discard
	command.Stderr = io.Discard
	if err := command.Start(); err != nil {
		return 0, err
	}
	pid := command.Process.Pid
	if err := command.Process.Release(); err != nil {
		return 0, err
	}
	return pid, nil
}

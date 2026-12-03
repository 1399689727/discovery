// 文件功能：定义 Discovery 的服务快照及监控端口选择规则。
package domain

import (
	"fmt"
	"sort"
)

// Service 描述本机发现的一个服务进程及其监听端口。
type Service struct {
	ID          string
	PID         int
	Name        string
	Ports       []int
	MonitorPort int
}

// Snapshot 是一次发现运行得到的服务集合，键为兼容历史文件的 PID:::service。
type Snapshot map[string]Service

// NormalizePorts 去重并升序排列端口，保证快照输出稳定。
func NormalizePorts(ports []int) []int {
	seen := make(map[int]struct{}, len(ports))
	result := make([]int, 0, len(ports))
	for _, port := range ports {
		if port <= 0 {
			continue
		}
		if _, ok := seen[port]; ok {
			continue
		}
		seen[port] = struct{}{}
		result = append(result, port)
	}
	sort.Ints(result)
	return result
}

// SelectMonitorPort 按当前服务规则从监听端口中选择监控端口。
func SelectMonitorPort(service string, ports []int) (int, error) {
	ports = NormalizePorts(ports)
	if len(ports) == 0 {
		return 0, fmt.Errorf("service %q has no valid listening port", service)
	}
	selectRange := func(min, max int) (int, error) {
		selected := 0
		for _, port := range ports {
			if port >= min && port <= max {
				selected = port
			}
		}
		if selected != 0 {
			return selected, nil
		}
		return 0, fmt.Errorf("service %q has no monitor port in range %d-%d", service, min, max)
	}
	switch service {
	case "codis-proxy":
		return selectRange(19000, 19008)
	case "beam.smp":
		return selectRange(15672, 15691)
	case "kafka":
		selected := 0
		for _, port := range ports {
			if (port >= 9092 && port <= 9098) || (port >= 19092 && port <= 19098) {
				selected = port
			}
		}
		if selected != 0 {
			return selected, nil
		}
		return 0, fmt.Errorf("service %q has no monitor port in Kafka ranges", service)
	case "zookeeper":
		return selectRange(2181, 2188)
	case "nacos":
		return selectRange(8848, 8857)
	case "canal-server":
		return ports[len(ports)-1], nil
	default:
		return ports[0], nil
	}
}

// NewService 创建规范化服务记录并按服务规则计算监控端口。
func NewService(pid int, name string, ports []int) (Service, error) {
	if pid <= 0 || name == "" {
		return Service{}, fmt.Errorf("pid and service name are required")
	}
	key := fmt.Sprintf("%d:::%s", pid, name)
	cleanPorts := NormalizePorts(ports)
	monitorPort, err := SelectMonitorPort(name, cleanPorts)
	if err != nil {
		return Service{}, err
	}
	return Service{ID: key, PID: pid, Name: name, Ports: cleanPorts, MonitorPort: monitorPort}, nil
}

// 文件功能：验证 Kafka exporter 端口映射、检查和显式启动流程。
package linux

import (
	"context"
	"errors"
	"testing"
	"time"

	"discovery/internal/domain"
)

// TestEnsureRunningStartsExporterAndExtendsSnapshot 验证缺失 exporter 会启动并加入快照。
func TestEnsureRunningStartsExporterAndExtendsSnapshot(t *testing.T) {
	listening := false
	starts := 0
	exporter := KafkaExporter{
		IP:   "192.0.2.10",
		Wait: func(time.Duration) {},
		Probe: func(string, time.Duration) error {
			if listening {
				return nil
			}
			return errors.New("closed")
		},
		Starter: ProcessStarterFunc(func(_ context.Context, name string, args ...string) (int, error) {
			starts++
			if name != defaultKafkaExporterBinary || len(args) != 2 || args[0] != "--kafka.server=192.0.2.10:9092" || args[1] != "--web.listen-address=:3002" {
				t.Fatalf("unexpected command %s %v", name, args)
			}
			listening = true
			return 456, nil
		}),
	}
	snapshot := domain.Snapshot{"123:::kafka": {ID: "123:::kafka", PID: 123, Name: "kafka", MonitorPort: 9092}}
	updated, err := exporter.EnsureRunning(snapshot)
	if err != nil {
		t.Fatalf("EnsureRunning(): %v", err)
	}
	if starts != 1 {
		t.Fatalf("start count = %d, want 1", starts)
	}
	if service, ok := updated["456:::kafka_exporter"]; !ok || service.MonitorPort != 3002 {
		t.Fatalf("exporter service missing or incorrect: %+v", service)
	}
	if len(snapshot) != 1 {
		t.Fatalf("input snapshot was mutated: %#v", snapshot)
	}
}

// TestCheckNeverStartsExporter 验证 query 检查不会调用启动器。
func TestCheckNeverStartsExporter(t *testing.T) {
	starts := 0
	exporter := KafkaExporter{
		Wait:  func(time.Duration) {},
		Probe: func(string, time.Duration) error { return errors.New("closed") },
		Starter: ProcessStarterFunc(func(context.Context, string, ...string) (int, error) {
			starts++
			return 0, nil
		}),
	}
	err := exporter.Check(domain.Snapshot{"123:::kafka": {ID: "123:::kafka", PID: 123, Name: "kafka", MonitorPort: 9092}})
	if err == nil {
		t.Fatal("Check() should report a missing exporter")
	}
	if starts != 0 {
		t.Fatalf("query started exporter %d times", starts)
	}
}

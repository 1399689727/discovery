// 文件功能：验证 Linux 服务发现的端口输出与 JAVAFeature 解析。
package linux

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"discovery/internal/config"
)

type staticCommandRunner struct{ output map[string]string }

// Output 返回测试为指定采集命令准备的固定结果。
func (r staticCommandRunner) Output(_ context.Context, command string) ([]byte, error) {
	output, ok := r.output[command]
	if !ok {
		return nil, fmt.Errorf("unexpected command %q", command)
	}
	return []byte(output), nil
}

// TestParsePortRows 验证格式错误的扫描行会被忽略。
func TestParsePortRows(t *testing.T) {
	got := parsePortRows("123/mysqld 3306\ninvalid\n0/nope 22\n456/redis-server 6379\n")
	want := []portRow{{PID: 123, Port: 3306, Name: "mysqld"}, {PID: 456, Port: 6379, Name: "redis-server"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parsePortRows() = %#v, want %#v", got, want)
	}
}

// TestParseJavaFeatures 验证 Java 特征配置解析和非法项报错。
func TestParseJavaFeatures(t *testing.T) {
	got, err := parseJavaFeatures("-Dzk:zookeeper|kafka.server:Kafka")
	if err != nil {
		t.Fatalf("parseJavaFeatures(): %v", err)
	}
	if got["-Dzk"] != "zookeeper" || got["kafka.server"] != "Kafka" {
		t.Fatalf("unexpected features: %v", got)
	}
	if _, err := parseJavaFeatures("missing-colon"); err == nil {
		t.Fatal("expected invalid feature entry to fail")
	}
}

// TestCollectorBuildsJavaAndNonJavaSnapshot 验证固定进程与端口样本产生规范化快照。
func TestCollectorBuildsJavaAndNonJavaSnapshot(t *testing.T) {
	procFS := t.TempDir()
	if err := os.Mkdir(filepath.Join(procFS, "42"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(procFS, "42", "status"), []byte("Name:\t mysqld\n"), 0600); err != nil {
		t.Fatal(err)
	}
	configValue := config.Config{App: config.AppConfig{
		Netstat:     "scan-nonjava",
		JavaNetstat: "scan-java",
		JAVAFeature: "-Drole=kafka:kafka",
	}}
	runner := staticCommandRunner{output: map[string]string{
		"scan-nonjava":                       "42/mysqld 3306\n",
		"scan-java":                          "84/java 9092\n",
		"ps -ef | grep -v grep | grep -w 84": "java -Drole=kafka service\n",
	}}
	snapshot, err := (Collector{Config: configValue, Runner: runner, ProcFS: procFS}).Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover(): %v", err)
	}
	if snapshot["42:::mysqld"].MonitorPort != 3306 || snapshot["84:::kafka"].MonitorPort != 9092 {
		t.Fatalf("unexpected snapshot: %#v", snapshot)
	}
}

// 文件功能：验证 DBA 请求格式、Telegraf 配置生成及受管清理边界。
package telegraf

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"discovery/internal/config"
	"discovery/internal/domain"
	"discovery/internal/platform/httpclient"
)

type fakeServiceManager struct {
	active   bool
	restarts int
}

// IsActive 返回测试预设的 Telegraf 服务状态。
func (f *fakeServiceManager) IsActive(context.Context, string) (bool, error) { return f.active, nil }

// Restart 记录重启次数并模拟服务恢复。
func (f *fakeServiceManager) Restart(context.Context, string) error {
	f.restarts++
	f.active = true
	return nil
}

type transportFunc func(*http.Request) (*http.Response, error)

// RoundTrip 将测试请求交给内存传输函数处理。
func (f transportFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

// TestCleanUsesLegacyEmptyPortsDeregister 验证清理时发送空 ports 并删除配置文件。
func TestCleanUsesLegacyEmptyPortsDeregister(t *testing.T) {
	file := t.TempDir() + "/discovery.conf"
	if err := os.WriteFile(file, []byte("managed"), 0600); err != nil {
		t.Fatal(err)
	}
	var waits int
	transport := transportFunc(func(request *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(request.Body)
		if request.URL.Path != "/api/v1/public/deregister_discovery/" {
			t.Fatalf("unexpected path %q", request.URL.Path)
		}
		if request.Header.Get("Authorization") != "Token placeholder" {
			t.Fatalf("unexpected auth header %q", request.Header.Get("Authorization"))
		}
		if got := string(body); got != `{"ip":"192.0.2.10","etcd":"cluster-a","ports":{}}` {
			t.Fatalf("request body = %s", got)
		}
		return response(`{"code":200}`), nil
	})
	manager := &fakeServiceManager{}
	backend := New(config.Config{App: config.AppConfig{IP: "192.0.2.10", DBAURL: "https://dba.invalid", DBATOKEN: "placeholder"}, Telegraf: config.TelegrafConfig{EtcdLocation: "cluster-a", PromeTelegrafConf: file}}, httpclient.Client{HTTP: &http.Client{Transport: transport}, Wait: func(time.Duration) { waits++ }}, manager)
	if err := backend.Clean(); err != nil {
		t.Fatalf("Clean(): %v", err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("Telegraf config was not removed: %v", err)
	}
	if manager.restarts != 1 {
		t.Fatalf("restart count = %d, want 1", manager.restarts)
	}
	if waits != 0 {
		t.Fatalf("unexpected retry wait count %d", waits)
	}
}

// TestUpdateRegistersDeltaAndRendersTaggedConfig 验证增量登记、标签和模板内容。
func TestUpdateRegistersDeltaAndRendersTaggedConfig(t *testing.T) {
	configPath := t.TempDir() + "/telegraf/discovery.conf"
	var gotBody string
	transport := transportFunc(func(request *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(request.Body)
		gotBody = string(body)
		if request.URL.Path != "/api/v1/public/discovery/" {
			t.Fatalf("unexpected path %q", request.URL.Path)
		}
		return response(`{"code":200,"data":{"9100":{"cluster":"cluster-a","bu":"payments","important":2}}}`), nil
	})
	manager := &fakeServiceManager{}
	backend := New(config.Config{App: config.AppConfig{IP: "192.0.2.10", DBAURL: "https://dba.invalid", DBATOKEN: "placeholder"}, Telegraf: config.TelegrafConfig{EtcdLocation: "cluster-a", PromeTelegrafConf: configPath}}, httpclient.Client{HTTP: &http.Client{Transport: transport}, Wait: func(time.Duration) {}}, manager)
	backend.Probe = func(middleware) error { return nil }
	snapshot := domain.Snapshot{"123:::nacos": {ID: "123:::nacos", PID: 123, Name: "nacos", MonitorPort: 9100}}
	if err := backend.Update(snapshot, map[string]int{"123:::nacos": 9100}); err != nil {
		t.Fatalf("Update(): %v", err)
	}
	if !strings.Contains(gotBody, `"9100":"123:::nacos"`) {
		t.Fatalf("DBA request missing port mapping: %s", gotBody)
	}
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"inputs.net_response", "inputs.prometheus", "payments", "cluster-a", "nacos"} {
		if !strings.Contains(string(content), expected) {
			t.Errorf("generated config does not contain %q", expected)
		}
	}
	if manager.restarts != 1 {
		t.Fatalf("restart count = %d, want 1", manager.restarts)
	}
}

// TestRenderConfigKeepsSupportedInputPlugins 验证现有服务类别仍生成对应 Telegraf 插件。
func TestRenderConfigKeepsSupportedInputPlugins(t *testing.T) {
	services := []middleware{
		{Host: "127.0.0.1", Port: 3306, Category: "mysqld", Username: "user", Password: "pass"},
		{Host: "127.0.0.1", Port: 6379, Category: "redis-server", Password: "pass"},
		{Host: "127.0.0.1", Port: 26379, Category: "redis-sentinel"},
		{Host: "127.0.0.1", Port: 27017, Category: "mongod", Username: "user", Password: "pass"},
		{Host: "127.0.0.1", Port: 15672, Category: "beam.smp", Username: "user", Password: "pass"},
		{Host: "127.0.0.1", Port: 3002, Category: "kafka_exporter"},
		{Host: "127.0.0.1", Port: 2181, Category: "zookeeper"},
		{Host: "127.0.0.1", Port: 8848, Category: "nacos"},
		{Host: "127.0.0.1", Port: 2379, Category: "etcd"},
		{Host: "127.0.0.1", Port: 11111, Category: "canal-server"},
		{Host: "127.0.0.1", Port: 9200, Category: "es", Username: "user", Password: "pass"},
		{Host: "127.0.0.1", Port: 6380, Category: "codis-server", Password: "pass"},
	}
	content, err := renderConfig(services)
	if err != nil {
		t.Fatalf("renderConfig(): %v", err)
	}
	for _, plugin := range []string{"inputs.net_response", "inputs.mysql", "inputs.redis", "inputs.redis_sentinel", "inputs.mongodb", "inputs.rabbitmq", "inputs.prometheus", "inputs.zookeeper", "inputs.elasticsearch"} {
		if !strings.Contains(string(content), "[["+plugin+"]]") {
			t.Errorf("generated config missing %s", plugin)
		}
	}
}

// TestRegisterRetriesTemporaryDBAFailure 验证 DBA 暂时不可用时按三秒间隔重试。
func TestRegisterRetriesTemporaryDBAFailure(t *testing.T) {
	attempts := 0
	waits := []time.Duration{}
	transport := transportFunc(func(request *http.Request) (*http.Response, error) {
		attempts++
		if request.Header.Get("Authorization") != "Token placeholder" {
			t.Fatalf("DBA auth header missing")
		}
		if attempts == 1 {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("temporary"))}, nil
		}
		return response(`{"code":200,"data":{}}`), nil
	})
	backend := New(config.Config{App: config.AppConfig{IP: "192.0.2.10", DBAURL: "https://dba.invalid", DBATOKEN: "placeholder"}, Telegraf: config.TelegrafConfig{EtcdLocation: "cluster-a"}}, httpclient.Client{HTTP: &http.Client{Transport: transport}, Wait: func(delay time.Duration) { waits = append(waits, delay) }}, &fakeServiceManager{})
	if _, err := backend.register(map[string]int{}); err != nil {
		t.Fatalf("register(): %v", err)
	}
	if attempts != 2 || len(waits) != 1 || waits[0] != 3*time.Second {
		t.Fatalf("attempts=%d waits=%v; expected one 3-second retry", attempts, waits)
	}
}

// response 构造带 JSON 内容的 HTTP 响应供内存传输使用。
func response(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

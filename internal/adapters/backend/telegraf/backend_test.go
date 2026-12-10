// 文件功能：验证 DBA 请求格式、Telegraf 配置生成及受管清理边界。
package telegraf

import (
	"context"
	"errors"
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
	if err := backend.Clean(context.Background()); err != nil {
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
	backend.probe = func(context.Context, middleware) error { return nil }
	snapshot := domain.Snapshot{"123:::nacos": {ID: "123:::nacos", PID: 123, Name: "nacos", MonitorPort: 9100}}
	if err := backend.Update(context.Background(), snapshot, map[string]int{"123:::nacos": 9100}); err != nil {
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

// TestUpdatePreflightsBeforeDBARegistration 验证可提前发现的输入、探测和路径错误不会调用 DBA。
func TestUpdatePreflightsBeforeDBARegistration(t *testing.T) {
	tests := []struct {
		name       string
		category   string
		credential string
		probeErr   error
		blockPath  bool
	}{
		{name: "malformed credentials", category: "es", credential: "invalid"},
		{name: "service probe failure", category: "es", credential: "monitor:::secret", probeErr: errors.New("probe failed")},
		{name: "unwritable config path", category: "es", credential: "monitor:::secret", blockPath: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			port := 9200
			if test.category == "redis-server" {
				port = 6379
			}
			service := domain.Service{ID: "1:::" + test.category, PID: 1, Name: test.category, Ports: []int{port}, MonitorPort: port}
			directory := t.TempDir()
			configPath := directory + "/telegraf/discovery.conf"
			if test.blockPath {
				blocker := directory + "/not-a-directory"
				if err := os.WriteFile(blocker, []byte("file"), 0600); err != nil {
					t.Fatal(err)
				}
				configPath = blocker + "/discovery.conf"
			}
			requests := 0
			backend := New(config.Config{
				App:      config.AppConfig{IP: "192.0.2.10", DBAURL: "https://dba.invalid", DBATOKEN: "placeholder"},
				Telegraf: config.TelegrafConfig{PromeTelegrafConf: configPath, ESUserPwd: test.credential},
			}, httpclient.Client{HTTP: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
				requests++
				return response(`{"code":200,"data":{}}`), nil
			})}}, &fakeServiceManager{})
			backend.probe = func(context.Context, middleware) error { return test.probeErr }
			err := backend.Update(context.Background(), domain.Snapshot{service.ID: service}, map[string]int{service.ID: service.MonitorPort})
			if err == nil {
				t.Fatal("expected preflight error")
			}
			if requests != 0 {
				t.Fatalf("DBA was called %d times before preflight completed", requests)
			}
		})
	}
}

// TestRedisPasswordAndProbeFailuresStillApplyTelegrafConfig 验证 Redis 密码或认证失败不阻止 DBA 登记和配置生成。
func TestRedisPasswordAndProbeFailuresStillApplyTelegrafConfig(t *testing.T) {
	configPath := t.TempDir() + "/telegraf/discovery.conf"
	requests := 0
	transport := transportFunc(func(request *http.Request) (*http.Response, error) {
		requests++
		if request.URL.Path != "/api/v1/public/discovery/" {
			t.Fatalf("unexpected path %q", request.URL.Path)
		}
		return response(`{"code":200,"data":{}}`), nil
	})
	manager := &fakeServiceManager{}
	backend := New(config.Config{
		App:      config.AppConfig{IP: "192.0.2.10", DBAURL: "https://dba.invalid", DBATOKEN: "placeholder"},
		Telegraf: config.TelegrafConfig{PromeTelegrafConf: configPath},
	}, httpclient.Client{HTTP: &http.Client{Transport: transport}}, manager)
	backend.redisPasswordReader = func(context.Context, middleware) (string, error) {
		return "", errors.New("Redis configuration is unreadable")
	}
	backend.probe = func(context.Context, middleware) error {
		return errors.New("Redis authentication failed")
	}
	service := domain.Service{ID: "1:::redis-server", PID: 1, Name: "redis-server", MonitorPort: 6379}
	err := backend.Update(context.Background(), domain.Snapshot{service.ID: service}, map[string]int{service.ID: service.MonitorPort})
	if err == nil || !strings.Contains(err.Error(), "password lookup failed") || !strings.Contains(err.Error(), "validate redis-server") {
		t.Fatalf("Update() error = %v, want reported Redis warnings", err)
	}
	content, readErr := os.ReadFile(configPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if requests != 1 || manager.restarts != 1 || !strings.Contains(string(content), "[[inputs.redis]]") {
		t.Fatalf("Redis warnings stopped registration/config apply: requests=%d restarts=%d config=%q", requests, manager.restarts, content)
	}
}

// TestUpdateSkipsEmptyDeltaPreservingManagedConfig 验证无增量时不清空配置、不登记 DBA 或重启服务。
func TestUpdateSkipsEmptyDeltaPreservingManagedConfig(t *testing.T) {
	configPath := t.TempDir() + "/discovery.conf"
	const original = "existing managed config"
	if err := os.WriteFile(configPath, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	requests := 0
	manager := &fakeServiceManager{}
	backend := New(config.Config{App: config.AppConfig{DBAURL: "https://dba.invalid"}, Telegraf: config.TelegrafConfig{PromeTelegrafConf: configPath}}, httpclient.Client{HTTP: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		requests++
		return response(`{"code":200,"data":{}}`), nil
	})}}, manager)
	if err := backend.Update(context.Background(), domain.Snapshot{}, map[string]int{}); err != nil {
		t.Fatalf("Update(): %v", err)
	}
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != original || requests != 0 || manager.restarts != 0 {
		t.Fatalf("empty delta changed state: config=%q requests=%d restarts=%d", content, requests, manager.restarts)
	}
}

// TestUpdateRendersFullSnapshotAndMergesCachedTags 验证增量登记后保留完整快照和既有端口标签。
func TestUpdateRendersFullSnapshotAndMergesCachedTags(t *testing.T) {
	directory := t.TempDir()
	configPath := directory + "/telegraf/discovery.conf"
	tagPath := directory + "/tags.json"
	if err := os.WriteFile(tagPath, []byte(`{"9100":{"cluster":"old-cluster","bu":"legacy","important":3}}`), 0600); err != nil {
		t.Fatal(err)
	}
	transport := transportFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path != "/api/v1/public/discovery/" {
			t.Fatalf("unexpected path %q", request.URL.Path)
		}
		return response(`{"code":200,"data":{"9200":{"cluster":"new-cluster","bu":"payments","important":1}}}`), nil
	})
	backend := New(config.Config{
		App:      config.AppConfig{IP: "192.0.2.10", DBAURL: "https://dba.invalid", DBATOKEN: "placeholder", PidServiceTagFile: tagPath},
		Telegraf: config.TelegrafConfig{PromeTelegrafConf: configPath},
	}, httpclient.Client{HTTP: &http.Client{Transport: transport}}, &fakeServiceManager{})
	backend.probe = func(context.Context, middleware) error { return nil }
	old := domain.Service{ID: "1:::nacos", PID: 1, Name: "nacos", MonitorPort: 9100}
	added := domain.Service{ID: "2:::etcd", PID: 2, Name: "etcd", MonitorPort: 9200}
	snapshot := domain.Snapshot{old.ID: old, added.ID: added}
	if err := backend.Update(context.Background(), snapshot, map[string]int{added.ID: added.MonitorPort}); err != nil {
		t.Fatalf("Update(): %v", err)
	}
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"nacos", "etcd", "old-cluster", "new-cluster"} {
		if !strings.Contains(string(content), expected) {
			t.Errorf("full Telegraf config missing %q", expected)
		}
	}
	tags, err := os.ReadFile(tagPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tags), "9100") || !strings.Contains(string(tags), "9200") {
		t.Fatalf("tag cache did not retain both ports: %s", tags)
	}
}

// TestApplyEmptySnapshotWritesAnEmptyManagedConfig 验证强制应用空快照时清空专用配置。
func TestApplyEmptySnapshotWritesAnEmptyManagedConfig(t *testing.T) {
	configPath := t.TempDir() + "/discovery.conf"
	var gotBody string
	transport := transportFunc(func(request *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(request.Body)
		gotBody = string(body)
		return response(`{"code":200,"data":{}}`), nil
	})
	manager := &fakeServiceManager{}
	backend := New(config.Config{
		App:      config.AppConfig{IP: "192.0.2.10", DBAURL: "https://dba.invalid", DBATOKEN: "placeholder"},
		Telegraf: config.TelegrafConfig{PromeTelegrafConf: configPath},
	}, httpclient.Client{HTTP: &http.Client{Transport: transport}}, manager)
	if err := backend.Apply(context.Background(), domain.Snapshot{}); err != nil {
		t.Fatalf("Apply(empty snapshot): %v", err)
	}
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotBody, `"ports":{}`) || strings.Contains(string(content), "[[inputs.") || manager.restarts != 1 {
		t.Fatalf("empty force apply state: body=%s config=%q restarts=%d", gotBody, content, manager.restarts)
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
	if _, err := backend.register(context.Background(), map[string]int{}); err != nil {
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

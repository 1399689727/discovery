// 文件功能：验证 N9E 后端租户、端口文件和自动分支的隔离行为。
package n9e

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"discovery/internal/config"
	"discovery/internal/domain"
	"discovery/internal/platform/httpclient"
)

type fakeServiceManager struct{ active bool }

// IsActive 返回测试设置的 N9E agent 状态。
func (f fakeServiceManager) IsActive(context.Context, string) (bool, error) { return f.active, nil }

type apiTransport func(*http.Request) (*http.Response, error)

// RoundTrip 调用测试提供的 N9E API 替身。
func (f apiTransport) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

type apiCall struct {
	method string
	path   string
	body   string
}

// newTestBackend 构造使用临时文件和内存 HTTP 传输的 N9E 后端。
func newTestBackend(t *testing.T, configValue config.Config, transport apiTransport) *Backend {
	t.Helper()
	return New(configValue, httpclient.Client{
		HTTP: &http.Client{Transport: transport},
		Wait: func(_ time.Duration) {},
	}, fakeServiceManager{active: true})
}

// apiResponse 创建指定状态和 JSON 内容的响应。
func apiResponse(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

// apiStatusResponse 构造指定 HTTP 状态的 API 响应。
func apiStatusResponse(status int, body string) *http.Response {
	response := apiResponse(body)
	response.StatusCode = status
	return response
}

// TestDeleteKeepsTenantAndManualBranches 验证 delete 不修改租户并保留人工分支。
func TestDeleteKeepsTenantAndManualBranches(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "30_3306"), []byte("mysqld\n"), 0600); err != nil {
		t.Fatal(err)
	}
	calls := []apiCall{}
	transport := apiTransport(func(request *http.Request) (*http.Response, error) {
		data, _ := io.ReadAll(request.Body)
		calls = append(calls, apiCall{method: request.Method, path: request.URL.Path, body: string(data)})
		switch request.URL.Path {
		case "/api/rdb/node/1/resources":
			return apiResponse(`{"dat":{"total":1,"list":[{"id":10,"ident":"192.0.2.10"}]}}`), nil
		case "/api/rdb/resources/bindings":
			return apiResponse(`{"dat":[{"nodes":[{"id":200,"path":"inner.db.mysqld"},{"id":201,"path":"inner.db.backup"},{"id":202,"path":"inner.other.redis"}]}]}`), nil
		case "/api/rdb/node/200/resources/unbind":
			return apiResponse(`{"code":200}`), nil
		default:
			t.Fatalf("unexpected N9E API call: %s %s", request.Method, request.URL.String())
			return nil, nil
		}
	})
	cfg := config.Config{App: config.AppConfig{IP: "192.0.2.10"}, N9E: config.N9EConfig{N9eURL: "https://n9e.invalid", N9eTOKEN: "placeholder", N9eAGENT: directory, N9ePATH: "db", N9eFREQUENCE: 30, N9eManualBranches: "backup"}}
	backend := newTestBackend(t, cfg, transport)
	if err := backend.Delete(context.Background()); err != nil {
		t.Fatalf("Delete(): %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory, "30_3306")); !os.IsNotExist(err) {
		t.Fatalf("N9E port monitor file was not removed: %v", err)
	}
	if len(calls) != 3 || calls[2].path != "/api/rdb/node/200/resources/unbind" {
		t.Fatalf("unexpected N9E calls: %+v", calls)
	}
	for _, call := range calls {
		if strings.Contains(call.path, "/tenant") {
			t.Fatalf("delete changed N9E tenant: %+v", call)
		}
	}
	if calls[2].body != `{"ids":[10]}` {
		t.Fatalf("unbind body = %s", calls[2].body)
	}
}

// TestUpdateSetsInnerTenantAndWritesCurrentSnapshot 验证 update 设置 inner 租户并维护全量端口文件。
func TestUpdateSetsInnerTenantAndWritesCurrentSnapshot(t *testing.T) {
	directory := t.TempDir()
	calls := []apiCall{}
	transport := apiTransport(func(request *http.Request) (*http.Response, error) {
		data, _ := io.ReadAll(request.Body)
		calls = append(calls, apiCall{method: request.Method, path: request.URL.Path, body: string(data)})
		switch request.URL.Path {
		case "/api/ams-ce/hosts/search":
			return apiResponse(`{"dat":[{"id":10,"tenant":"default"}]}`), nil
		case "/api/ams-ce/hosts/tenant", "/api/rdb/node/42/resources/bind":
			return apiResponse(`{"code":200}`), nil
		default:
			t.Fatalf("unexpected N9E API call: %s %s", request.Method, request.URL.String())
			return nil, nil
		}
	})
	cfg := config.Config{App: config.AppConfig{IP: "192.0.2.10"}, N9E: config.N9EConfig{N9eURL: "https://n9e.invalid", N9eTOKEN: "placeholder", N9eAGENT: directory, N9ePATH: "db", N9eFREQUENCE: 30, N9eBranches: "mysqld:42"}}
	backend := newTestBackend(t, cfg, transport)
	snapshot := domain.Snapshot{"123:::mysqld": {ID: "123:::mysqld", PID: 123, Name: "mysqld", Ports: []int{3306}, MonitorPort: 3306}}
	if err := backend.Update(context.Background(), snapshot, map[string]int{"123:::mysqld": 3306}); err != nil {
		t.Fatalf("Update(): %v", err)
	}
	file := filepath.Join(directory, "30_3306")
	data, err := os.ReadFile(file)
	if err != nil || string(data) != "mysqld\n" {
		t.Fatalf("port file = %q, %v", data, err)
	}
	if len(calls) != 3 || calls[0].method != http.MethodGet || calls[1].method != http.MethodPut || calls[2].path != "/api/rdb/node/42/resources/bind" {
		t.Fatalf("unexpected N9E calls: %+v", calls)
	}
	if calls[1].body != `{"tenant":"inner","ids":[10]}` {
		t.Fatalf("tenant update body = %s", calls[1].body)
	}
}

// TestUpdateRetriesTemporaryN9EFailure 验证 N9E 临时服务错误会等待三秒并重试。
func TestUpdateRetriesTemporaryN9EFailure(t *testing.T) {
	directory := t.TempDir()
	searches := 0
	waits := []time.Duration{}
	transport := apiTransport(func(request *http.Request) (*http.Response, error) {
		if request.Header.Get("X-User-Token") != "placeholder" {
			t.Fatalf("N9E token header missing")
		}
		if request.URL.Path != "/api/ams-ce/hosts/search" {
			t.Fatalf("unexpected API path %q", request.URL.Path)
		}
		searches++
		if searches == 1 {
			return apiStatusResponse(http.StatusServiceUnavailable, "temporary"), nil
		}
		return apiResponse(`{"dat":[{"id":10,"tenant":"inner"}]}`), nil
	})
	cfg := config.Config{App: config.AppConfig{IP: "192.0.2.10"}, N9E: config.N9EConfig{N9eURL: "https://n9e.invalid", N9eTOKEN: "placeholder", N9eAGENT: directory, N9ePATH: "db", N9eFREQUENCE: 30}}
	backend := New(cfg, httpclient.Client{HTTP: &http.Client{Transport: transport}, Wait: func(delay time.Duration) { waits = append(waits, delay) }}, fakeServiceManager{active: true})
	if err := backend.Update(context.Background(), domain.Snapshot{}, nil); err != nil {
		t.Fatalf("Update(): %v", err)
	}
	if searches != 2 || len(waits) != 1 || waits[0] != 3*time.Second {
		t.Fatalf("searches=%d waits=%v; expected one 3-second retry", searches, waits)
	}
}

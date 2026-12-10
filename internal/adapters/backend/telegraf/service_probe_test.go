// 文件功能：验证 Telegraf 服务凭据、重试和 Redis 配置读取逻辑。
package telegraf

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"discovery/internal/config"
	"discovery/internal/platform/httpclient"
)

// TestServiceCredentialsDistinguishesAnonymousValidAndMalformed 验证匿名、有效及格式错误凭据的区别。
func TestServiceCredentialsDistinguishesAnonymousValidAndMalformed(t *testing.T) {
	for _, test := range []struct {
		name     string
		value    string
		wantUser string
		wantPass string
		wantErr  bool
	}{
		{name: "anonymous"},
		{name: "valid", value: "monitor:::secret", wantUser: "monitor", wantPass: "secret"},
		{name: "malformed", value: "secret", wantErr: true},
		{name: "empty username", value: ":::secret", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			user, pass, enabled, err := serviceCredentials(config.Config{Telegraf: config.TelegrafConfig{ESUserPwd: test.value}}, "es")
			if (err != nil) != test.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, test.wantErr)
			}
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Fatalf("credential leaked in error: %v", err)
			}
			if user != test.wantUser || pass != test.wantPass || enabled != (test.wantUser != "") {
				t.Fatalf("got (%q,%q,%v)", user, pass, enabled)
			}
		})
	}
}

// TestRedisPasswordReadsExactCodisPortAndRejectsAmbiguity 验证 Codis 端口精确匹配和歧义报告。
func TestRedisPasswordReadsExactCodisPortAndRejectsAmbiguity(t *testing.T) {
	dir := t.TempDir()
	matching := filepath.Join(dir, "redis_6380.conf")
	decoy := filepath.Join(dir, "redis_16380.conf")
	if err := os.WriteFile(matching, []byte("requirepass 'redis-secret'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(decoy, []byte("requirepass decoy\n"), 0600); err != nil {
		t.Fatal(err)
	}
	service := middleware{Category: "codis-server", Port: 6380}
	got, err := redisPasswordFromPaths(context.Background(), service, filepath.Join(dir, "none.conf"), filepath.Join(dir, "redis_*.conf"))
	if err != nil || got != "redis-secret" {
		t.Fatalf("password=%q err=%v", got, err)
	}
	ambiguous := filepath.Join(dir, "redis-6380.conf")
	if err := os.WriteFile(ambiguous, []byte("requirepass other\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := redisPasswordFromPaths(context.Background(), service, filepath.Join(dir, "none.conf"), filepath.Join(dir, "redis*.conf")); err == nil || strings.Contains(err.Error(), "redis-secret") {
		t.Fatalf("expected safe ambiguity error, got %v", err)
	}
}

// TestRedisPasswordReportsMalformedAndGlobErrors 验证密码指令及文件匹配错误不会静默通过。
func TestRedisPasswordReportsMalformedAndGlobErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "redis.conf")
	if err := os.WriteFile(file, []byte("requirepass\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := redisPasswordFromPaths(context.Background(), middleware{Port: 6379}, file, ""); err == nil {
		t.Fatal("expected malformed requirepass error")
	}
	if _, err := redisPasswordFromPaths(context.Background(), middleware{Category: "codis-server", Port: 6379}, file, "["); err == nil {
		t.Fatal("expected glob pattern error")
	}
	if _, err := redisPasswordFromPaths(context.Background(), middleware{Port: 6379}, dir, ""); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("expected safe file read error, got %v", err)
	}
}

// TestHTTPServiceProbeUsesBasicAuthAndRetriesOnce 验证 HTTP Basic Auth 与三秒后单次重试。
func TestHTTPServiceProbeUsesBasicAuthAndRetriesOnce(t *testing.T) {
	attempts := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		user, pass, ok := r.BasicAuth()
		if !ok || user != "monitor" || pass != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if attempts == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	transport := transportFunc(func(request *http.Request) (*http.Response, error) {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder.Result(), nil
	})
	var delay time.Duration
	backend := &Backend{http: httpclient.Client{HTTP: &http.Client{Transport: transport}}, wait: func(d time.Duration) { delay = d }}
	if err := checkHTTPService(context.Background(), backend, middleware{Host: "127.0.0.1", Port: 9200, Category: "es", Username: "monitor", Password: "secret"}); err != nil {
		t.Fatalf("probe: %v", err)
	}
	if attempts != 2 || delay != 3*time.Second {
		t.Fatalf("attempts=%d delay=%v", attempts, delay)
	}
}

// TestHTTPServiceDispatchAvoidsRedundantTCPProbe 验证 HTTP 协议探测直接执行一次 HTTP 请求。
func TestHTTPServiceDispatchAvoidsRedundantTCPProbe(t *testing.T) {
	requests := 0
	transport := transportFunc(func(*http.Request) (*http.Response, error) {
		requests++
		return response(`ok`), nil
	})
	backend := &Backend{http: httpclient.Client{HTTP: &http.Client{Transport: transport}}}
	service := middleware{Host: "unresolvable.invalid", Port: 9200, Category: "es"}
	if err := checkService(context.Background(), backend, service); err != nil {
		t.Fatalf("checkService(): %v", err)
	}
	if requests != 1 {
		t.Fatalf("HTTP requests = %d, want 1 without a separate TCP probe", requests)
	}
}

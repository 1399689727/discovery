// 文件功能：验证 HTTP 客户端的安全重试、等待时长和不重放策略。
package httpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transportFunc func(*http.Request) (*http.Response, error)

// RoundTrip 调用注入的传输替身。
func (f transportFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

// response 创建测试所需 HTTP 响应。
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

// TestDoStopsRetryWaitWhenContextIsCanceled 验证重试等待期间取消后不会再次发送请求。
func TestDoStopsRetryWaitWhenContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	client := Client{
		HTTP: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
			calls++
			return response(http.StatusServiceUnavailable, "temporary"), nil
		})},
		Wait: func(time.Duration) { cancel() },
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://service.invalid/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(request, true); !errors.Is(err, context.Canceled) {
		t.Fatalf("Do() error = %v, want context.Canceled", err)
	}
	if calls != 1 {
		t.Fatalf("request attempts = %d, want 1", calls)
	}
}

// TestDoRetriesSafeRequest 验证允许重试的请求在首次传输失败后等待 3 秒并重试一次。
func TestDoRetriesSafeRequest(t *testing.T) {
	calls := 0
	waited := false
	client := Client{
		HTTP: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				return nil, errors.New("temporary network failure")
			}
			return response(http.StatusOK, "ok"), nil
		})},
		Wait: func(delay time.Duration) { waited = delay == 3*time.Second },
	}
	request, err := http.NewRequest(http.MethodGet, "https://service.invalid/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Do(request, true)
	if err != nil {
		t.Fatalf("Do(): %v", err)
	}
	_ = result.Body.Close()
	if calls != 2 || !waited {
		t.Fatalf("calls=%d waited=%v, want 2 calls and 3 second wait", calls, waited)
	}
}

// TestDoDoesNotRetryUnsafeRequest 验证未声明安全重放的请求失败后不会自动重发。
func TestDoDoesNotRetryUnsafeRequest(t *testing.T) {
	calls := 0
	client := Client{HTTP: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("network failure")
	})}}
	request, err := http.NewRequest(http.MethodPost, "https://service.invalid/register", strings.NewReader("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(request, false); err == nil {
		t.Fatal("expected transport error")
	}
	if calls != 1 {
		t.Fatalf("unsafe request was attempted %d times", calls)
	}
}

// TestDoRedactsEndpointSecrets 验证传输错误不会把 URL 查询参数中的凭据写入错误文本。
func TestDoRedactsEndpointSecrets(t *testing.T) {
	client := Client{HTTP: &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("dial %s failed", request.URL.String())
	})}}
	request, err := http.NewRequest(http.MethodGet, "https://service.invalid/status?token=private-token", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Do(request, false)
	if err == nil || strings.Contains(err.Error(), "private-token") {
		t.Fatalf("unexpected redaction result: %v", err)
	}
}

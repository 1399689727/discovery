// 文件功能：验证飞书通知请求格式和单次重试策略。
package notify

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip 执行测试提供的 HTTP 往返替身。
func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

// fakeResponse 创建包含指定状态码和响应体的 HTTP 响应。
func fakeResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

// TestFeishuNotifierRetriesAfterFailure 验证首次请求失败后等待并重试一次。
func TestFeishuNotifierRetriesAfterFailure(t *testing.T) {
	requests := 0
	waited := false
	notifier := FeishuNotifier{
		WebhookToken: "test-token",
		HostIP:       "127.0.0.1",
		Endpoint:     "https://example.invalid/webhook",
		Client: &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			requests++
			if requests == 1 {
				return fakeResponse(http.StatusServiceUnavailable, "temporary"), nil
			}
			return fakeResponse(http.StatusOK, `{"code":0}`), nil
		})},
		Wait: func(duration time.Duration) {
			waited = duration == 3*time.Second
		},
	}
	if err := notifier.Notify(context.Background(), "failure detail"); err != nil {
		t.Fatalf("Notify(): %v", err)
	}
	if requests != 2 || !waited {
		t.Fatalf("requests=%d waited=%v, want 2 requests and a 3 second wait", requests, waited)
	}
}

// TestFeishuNotifierEscapesMessage 验证消息通过 JSON 编码而非字符串拼接。
func TestFeishuNotifierEscapesMessage(t *testing.T) {
	var body string
	notifier := FeishuNotifier{WebhookToken: "test-token", Endpoint: "https://example.invalid/webhook", Client: &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		data, _ := io.ReadAll(request.Body)
		body = string(data)
		return fakeResponse(http.StatusOK, `{"code":0}`), nil
	})}}
	if err := notifier.Notify(context.Background(), "line one\n\"line two\""); err != nil {
		t.Fatalf("Notify(): %v", err)
	}
	if !strings.Contains(body, `\n`) || !strings.Contains(body, `\"line two\"`) {
		t.Fatalf("message was not JSON escaped: %s", body)
	}
}

// TestFeishuNotifierDoesNotLeakWebhookToken 验证传输错误不会暴露 webhook 路径令牌。
func TestFeishuNotifierDoesNotLeakWebhookToken(t *testing.T) {
	notifier := FeishuNotifier{
		WebhookToken: "private-token",
		Endpoint:     "https://example.invalid/open-apis/bot/hook/private-token",
		Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("network unavailable")
		})},
		Wait: func(time.Duration) {},
	}
	err := notifier.Notify(context.Background(), "test")
	if err == nil || strings.Contains(err.Error(), "private-token") {
		t.Fatalf("unexpected webhook error: %v", err)
	}
}

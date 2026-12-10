// 文件功能：为外部 HTTP API 提供超时、响应读取和受控重试能力。
package httpclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client 封装 HTTP 请求策略，Wait 可替换以便隔离测试。
type Client struct {
	HTTP  *http.Client
	Wait  func(time.Duration)
	Delay time.Duration
}

// Do 执行请求；仅调用方确认可安全重放时才在失败后重试一次。
func (c Client) Do(request *http.Request, retrySafe bool) (*http.Response, error) {
	if request == nil || request.URL == nil {
		return nil, fmt.Errorf("HTTP request is nil")
	}
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	delay := c.Delay
	if delay == 0 {
		delay = 3 * time.Second
	}
	attempts := 1
	if retrySafe {
		attempts = 2
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			if err := waitContext(request.Context(), c.Wait, delay); err != nil {
				return nil, err
			}
		}
		current := request
		if attempt > 0 {
			var err error
			current, err = cloneRequest(request)
			if err != nil {
				return nil, err
			}
		}
		response, err := httpClient.Do(current)
		if err == nil && (response.StatusCode < http.StatusInternalServerError && response.StatusCode != http.StatusTooManyRequests) {
			return response, nil
		}
		if response != nil {
			_, _ = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()
		}
		if err != nil {
			lastErr = fmt.Errorf("HTTP %s request to %s failed (%T)", request.Method, request.URL.Hostname(), err)
		} else {
			lastErr = fmt.Errorf("HTTP %s request to %s returned status %d", request.Method, request.URL.Hostname(), response.StatusCode)
		}
	}
	return nil, lastErr
}

// waitContext 等待重试间隔，并在请求取消时立即结束等待。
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

// DoJSON 执行 JSON API 请求并读取响应体，安全重放必须显式声明。
func (c Client) DoJSON(ctx context.Context, method, endpoint string, body []byte, headers http.Header, retrySafe bool) (int, []byte, error) {
	request, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, nil, fmt.Errorf("create HTTP request failed (%T)", err)
	}
	for key, values := range headers {
		for _, value := range values {
			request.Header.Add(key, value)
		}
	}
	response, err := c.Do(request, retrySafe)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return response.StatusCode, nil, fmt.Errorf("read HTTP response failed (%T)", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return response.StatusCode, data, fmt.Errorf("HTTP request returned status %d", response.StatusCode)
	}
	return response.StatusCode, data, nil
}

// cloneRequest 为每次尝试创建独立 request 和可重放 body。
func cloneRequest(request *http.Request) (*http.Request, error) {
	cloned := request.Clone(request.Context())
	if request.Body == nil || request.Body == http.NoBody {
		return cloned, nil
	}
	if request.GetBody == nil {
		return nil, fmt.Errorf("HTTP request body cannot be replayed safely")
	}
	body, err := request.GetBody()
	if err != nil {
		return nil, fmt.Errorf("recreate HTTP request body failed (%T)", err)
	}
	cloned.Body = body
	return cloned, nil
}

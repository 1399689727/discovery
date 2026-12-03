// 文件功能：通过飞书自定义机器人发送文本告警，并按项目约定重试一次。
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// FeishuNotifier 发送飞书自定义机器人通知。
type FeishuNotifier struct {
	WebhookToken string
	HostIP       string
	Endpoint     string
	Client       *http.Client
	Wait         func(time.Duration)
}

type feishuMessage struct {
	MessageType string `json:"msg_type"`
	Content     struct {
		Text string `json:"text"`
	} `json:"content"`
}

type feishuResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// Notify 向飞书发送文本消息；首次失败后等待 3 秒并重试一次。
func (n FeishuNotifier) Notify(message string) error {
	if strings.TrimSpace(message) == "" {
		return nil
	}
	if strings.TrimSpace(n.WebhookToken) == "" {
		return fmt.Errorf("Feishu webhook token is not configured")
	}
	payload := feishuMessage{MessageType: "text"}
	payload.Content.Text = fmt.Sprintf("[%s] discovery_alert: %s", n.HostIP, message)
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode Feishu message: %w", err)
	}
	client := n.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	wait := n.Wait
	if wait == nil {
		wait = time.Sleep
	}
	endpoint := strings.TrimSpace(n.Endpoint)
	if endpoint == "" {
		endpoint = "https://open.feishu.cn/open-apis/bot/v2/hook/" + strings.TrimSpace(n.WebhookToken)
	}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			wait(3 * time.Second)
		}
		lastErr = n.send(client, endpoint, data)
		if lastErr == nil {
			return nil
		}
	}
	return fmt.Errorf("send Feishu notification after retry: %w", lastErr)
}

// send 执行一次飞书请求并检查 HTTP 与机器人响应状态。
func (n FeishuNotifier) send(client *http.Client, endpoint string, data []byte) error {
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("create Feishu request failed (%T)", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("post Feishu notification failed (%T)", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read Feishu response: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("Feishu returned HTTP status %d", response.StatusCode)
	}
	var result feishuResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("decode Feishu response: %w", err)
	}
	if result.Code != 0 {
		return fmt.Errorf("Feishu rejected notification with code %d: %s", result.Code, result.Msg)
	}
	return nil
}

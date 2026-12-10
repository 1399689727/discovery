// 文件功能：实现 Telegraf 后端使用的 DBA 端口登记与注销 API。
package telegraf

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// register 按旧 DBA 协议提交增量端口并取得端口标签。
func (b *Backend) register(ctx context.Context, delta map[string]int) (map[int]portTag, error) {
	ports := make(map[int]string, len(delta))
	for id, port := range delta {
		if port > 0 {
			ports[port] = id
		}
	}
	request := dbaRequest{IP: b.config.App.IP, Etcd: b.config.Telegraf.EtcdLocation, Ports: ports}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode DBA register request failed")
	}
	var response dbaRegisterResponse
	if err := b.dbaRequest(ctx, "/api/v1/public/discovery/", body, &response); err != nil {
		return nil, fmt.Errorf("DBA register request failed: %w", err)
	}
	if response.Code != http.StatusOK {
		return nil, fmt.Errorf("DBA register returned code %d", response.Code)
	}
	if response.Data == nil {
		response.Data = map[int]portTag{}
	}
	return response.Data, nil
}

// loadTags 读取最近一次 DBA 返回的端口标签；缓存不存在时返回空集合。
func (b *Backend) loadTags(ctx context.Context) (map[int]portTag, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path := strings.TrimSpace(b.config.App.PidServiceTagFile)
	if path == "" {
		return map[int]portTag{}, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return map[int]portTag{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read port tag cache failed (%T)", err)
	}
	tags := map[int]portTag{}
	if err := json.Unmarshal(data, &tags); err != nil {
		return nil, fmt.Errorf("decode port tag cache failed (%T)", err)
	}
	return tags, nil
}

// deregisterEmpty 使用旧实现的空 ports 映射注销当前主机。
func (b *Backend) deregisterEmpty(ctx context.Context) error {
	body, err := json.Marshal(dbaRequest{IP: b.config.App.IP, Etcd: b.config.Telegraf.EtcdLocation, Ports: map[int]string{}})
	if err != nil {
		return fmt.Errorf("encode DBA deregister request failed")
	}
	var response dbaDeregisterResponse
	if err := b.dbaRequest(ctx, "/api/v1/public/deregister_discovery/", body, &response); err != nil {
		return err
	}
	if response.Code != http.StatusOK {
		return fmt.Errorf("DBA deregister returned code %d", response.Code)
	}
	return nil
}

// dbaRequest 通过带认证的可重试 http 客户端访问 DBA 接口。
func (b *Backend) dbaRequest(ctx context.Context, path string, body []byte, result interface{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	base := strings.TrimRight(strings.TrimSpace(b.config.App.DBAURL), "/")
	if base == "" {
		return fmt.Errorf("DBA URL is empty")
	}
	endpoint := base + path
	headers := make(http.Header)
	headers.Set("Content-Type", "application/json")
	headers.Set("Authorization", "Token "+b.config.App.DBATOKEN)
	_, data, err := b.http.DoJSON(ctx, http.MethodPost, endpoint, body, headers, true)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode DBA response failed (%T)", err)
	}
	return nil
}

// writeTags 将 DBA 返回的端口标签以原 JSON 格式保存到本地缓存文件。
func (b *Backend) writeTags(ctx context.Context, tags map[int]portTag) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path := strings.TrimSpace(b.config.App.PidServiceTagFile)
	if path == "" {
		return nil
	}
	data, err := json.MarshalIndent(tags, "", " ")
	if err != nil {
		return fmt.Errorf("encode port tags failed")
	}
	if err := atomicWrite(ctx, path, data, 0644); err != nil {
		return fmt.Errorf("write port tag cache failed: %w", err)
	}
	return nil
}

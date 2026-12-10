// 文件功能：实现 N9E v3 agent、主机租户、端口文件和服务分支的后端适配器。
package n9e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"discovery/internal/app/ports"
	"discovery/internal/config"
	"discovery/internal/domain"
	"discovery/internal/platform/httpclient"
)

const n9eAgentUnit = "n9e-agent.service"
const n9eHostRootID = 1

// Backend 依赖已加载配置、HTTP 客户端和 Linux 服务管理器。
type Backend struct {
	config   config.Config
	http     httpclient.Client
	services ServiceStatus
}

// ServiceStatus 定义 N9E agent 的最小 systemd 状态检查能力。
type ServiceStatus interface {
	IsActive(context.Context, string) (bool, error)
}

type hostTenantResponse struct {
	Dat []struct {
		ID     int64  `json:"id"`
		Tenant string `json:"tenant"`
	} `json:"dat"`
}

type hostListResponse struct {
	Dat struct {
		List []struct {
			ID    int             `json:"id"`
			Ident json.RawMessage `json:"ident"`
		} `json:"list"`
		Total int `json:"total"`
	} `json:"dat"`
}

type bindingsResponse struct {
	Dat []struct {
		Nodes []struct {
			ID   int    `json:"id"`
			Path string `json:"path"`
		} `json:"nodes"`
	} `json:"dat"`
}

// New 创建注入 HTTP 客户端和 Linux 服务管理器的 N9E 后端。
func New(cfg config.Config, client httpclient.Client, services ServiceStatus) *Backend {
	return &Backend{config: cfg, http: client, services: services}
}

// Name 返回后端名称。
func (b *Backend) Name() string { return "N9E v3" }

// Query 只检查 N9E agent 状态，不读取或修改租户和监控资源。
func (b *Backend) Query(ctx context.Context) error { return b.checkAgent(ctx) }

// Update 确保主机租户、写入当前端口文件并绑定当前发现服务的自动分支。
func (b *Backend) Update(ctx context.Context, snapshot domain.Snapshot, _ map[string]int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := b.checkAgent(ctx); err != nil {
		return err
	}
	if err := b.ensureInnerTenant(ctx); err != nil {
		return err
	}
	if err := b.writePortFiles(ctx, snapshot); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return b.bindServiceBranches(ctx, snapshot)
}

// Clean 清理 Discovery 专用端口目录内容和 N9E 自动维护服务分支。
func (b *Backend) Clean(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := b.checkAgent(ctx); err != nil {
		return err
	}
	var cleanupErrors []string
	if err := b.clearPortFiles(ctx); err != nil {
		cleanupErrors = append(cleanupErrors, "N9E port files: "+err.Error())
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := b.unbindAutomaticBranches(ctx); err != nil {
		cleanupErrors = append(cleanupErrors, "N9E service branches: "+err.Error())
	}
	if len(cleanupErrors) > 0 {
		return fmt.Errorf("%s", strings.Join(cleanupErrors, "; "))
	}
	return nil
}

// Apply 将完整服务快照应用到 N9E。
func (b *Backend) Apply(ctx context.Context, snapshot domain.Snapshot) error {
	return b.Update(ctx, snapshot, nil)
}

// Delete 清理 Discovery 管理的 N9E 资源，不注册或变更主机租户。
func (b *Backend) Delete(ctx context.Context) error { return b.Clean(ctx) }

// checkAgent 使用 systemd 查询 N9E agent 是否运行。
func (b *Backend) checkAgent(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if b.services == nil {
		return fmt.Errorf("N9E service manager is not configured")
	}
	active, err := b.services.IsActive(ctx, n9eAgentUnit)
	if err != nil {
		return err
	}
	if !active {
		return fmt.Errorf("systemd unit %s is not active", n9eAgentUnit)
	}
	return nil
}

// ensureInnerTenant 确认本机已注册且属于 inner 租户，必要时将主机租户更新为 inner。
func (b *Backend) ensureInnerTenant(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	query := url.Values{}
	query.Set("batch", b.config.App.IP)
	query.Set("field", "ident")
	query.Set("limit", "10")
	query.Set("p", "1")
	var result hostTenantResponse
	if err := b.requestJSON(ctx, http.MethodGet, "/api/ams-ce/hosts/search?"+query.Encode(), nil, &result); err != nil {
		return fmt.Errorf("query N9E host tenant: %w", err)
	}
	if len(result.Dat) == 0 {
		return fmt.Errorf("host %q is not registered in N9E", b.config.App.IP)
	}
	host := result.Dat[0]
	if host.Tenant == "inner" {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := json.Marshal(struct {
		Tenant string  `json:"tenant"`
		IDs    []int64 `json:"ids"`
	}{Tenant: "inner", IDs: []int64{host.ID}})
	if err != nil {
		return fmt.Errorf("encode N9E tenant update failed (%T)", err)
	}
	if err := b.requestJSON(ctx, http.MethodPut, "/api/ams-ce/hosts/tenant", body, nil); err != nil {
		return fmt.Errorf("set N9E host tenant to inner: %w", err)
	}
	return nil
}

// writePortFiles 写入当前快照对应的 N9E 端口存活探测文件。
func (b *Backend) writePortFiles(ctx context.Context, snapshot domain.Snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	directory := strings.TrimSpace(b.config.N9E.N9eAGENT)
	if directory == "" {
		return fmt.Errorf("N9E port monitor directory is empty")
	}
	if err := os.MkdirAll(directory, 0750); err != nil {
		return fmt.Errorf("create N9E port directory: %w", err)
	}
	ids := make([]string, 0, len(snapshot))
	for id := range snapshot {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		service := snapshot[id]
		if service.MonitorPort <= 0 {
			return fmt.Errorf("service %q has invalid monitor port", id)
		}
		name := fmt.Sprintf("%d_%d", b.config.N9E.N9eFREQUENCE, service.MonitorPort)
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, []byte(service.Name+"\n"), 0640); err != nil {
			return fmt.Errorf("write N9E port file: %w", err)
		}
	}
	return nil
}

// clearPortFiles 删除 Discovery 专用 N9E 端口目录中的受管理条目并保留目录本身。
func (b *Backend) clearPortFiles(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	directory := strings.TrimSpace(b.config.N9E.N9eAGENT)
	if directory == "" {
		return fmt.Errorf("N9E port monitor directory is empty")
	}
	entries, err := os.ReadDir(directory)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read N9E port directory: %w", err)
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := os.RemoveAll(filepath.Join(directory, entry.Name())); err != nil {
			return fmt.Errorf("remove N9E port entry: %w", err)
		}
	}
	return nil
}

// bindServiceBranches 将当前快照中配置过的服务绑定到对应 N9E 分支。
func (b *Backend) bindServiceBranches(ctx context.Context, snapshot domain.Snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	branches, err := b.config.N9EServiceBranches()
	if err != nil {
		return err
	}
	branchIDs := map[int]struct{}{}
	for _, service := range snapshot {
		if branchID, ok := branches[service.Name]; ok {
			branchIDs[branchID] = struct{}{}
		}
	}
	ids := make([]int, 0, len(branchIDs))
	for id := range branchIDs {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	body, err := json.Marshal(map[string]interface{}{"FIELD": "ident", "ITEMS": []string{b.config.App.IP}})
	if err != nil {
		return fmt.Errorf("encode N9E host selector failed (%T)", err)
	}
	for _, branchID := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		path := fmt.Sprintf("/api/rdb/node/%d/resources/bind", branchID)
		if err := b.requestJSON(ctx, http.MethodPost, path, body, nil); err != nil {
			return fmt.Errorf("bind N9E service branch %d: %w", branchID, err)
		}
	}
	return nil
}

// unbindAutomaticBranches 查找并解绑目标数据库路径下非人工维护的分支。
func (b *Backend) unbindAutomaticBranches(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	hostID, err := b.findHostID(ctx)
	if err != nil {
		return err
	}
	if hostID == 0 {
		return nil
	}
	nodes, err := b.listManagedNodes(ctx, hostID)
	if err != nil {
		return err
	}
	for _, nodeID := range nodes {
		if err := ctx.Err(); err != nil {
			return err
		}
		body, err := json.Marshal(map[string][]int{"ids": {hostID}})
		if err != nil {
			return fmt.Errorf("encode N9E unbind request failed (%T)", err)
		}
		path := fmt.Sprintf("/api/rdb/node/%d/resources/unbind", nodeID)
		if err := b.requestJSON(ctx, http.MethodPost, path, body, nil); err != nil {
			return fmt.Errorf("unbind N9E service branch %d: %w", nodeID, err)
		}
	}
	return nil
}

// findHostID 查询 N9E 中与本机 IP 匹配的主机 ID。
func (b *Backend) findHostID(ctx context.Context) (int, error) {
	query := url.Values{}
	query.Set("limit", "100")
	query.Set("p", "1")
	query.Set("query", b.config.App.IP)
	path := fmt.Sprintf("/api/rdb/node/%d/resources?%s", n9eHostRootID, query.Encode())
	var result hostListResponse
	if err := b.requestJSON(ctx, http.MethodGet, path, nil, &result); err != nil {
		return 0, fmt.Errorf("query N9E host ID: %w", err)
	}
	for _, host := range result.Dat.List {
		var ident string
		if err := json.Unmarshal(host.Ident, &ident); err == nil && ident == b.config.App.IP {
			return host.ID, nil
		}
	}
	return 0, nil
}

// listManagedNodes 获取配置根路径内可自动维护且不属于人工分支清单的节点 ID。
func (b *Backend) listManagedNodes(ctx context.Context, hostID int) ([]int, error) {
	path := fmt.Sprintf("/api/rdb/resources/bindings?ids=%d", hostID)
	var result bindingsResponse
	if err := b.requestJSON(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, fmt.Errorf("query N9E service bindings: %w", err)
	}
	manual := b.config.N9EManualBranches()
	nodes := []int{}
	seen := map[int]struct{}{}
	for _, data := range result.Dat {
		for _, node := range data.Nodes {
			parts := strings.Split(node.Path, ".")
			if len(parts) < 3 || parts[1] != b.config.N9E.N9ePATH || node.ID <= 0 {
				continue
			}
			if _, isManual := manual[parts[2]]; isManual {
				continue
			}
			if _, exists := seen[node.ID]; exists {
				continue
			}
			seen[node.ID] = struct{}{}
			nodes = append(nodes, node.ID)
		}
	}
	sort.Ints(nodes)
	return nodes, nil
}

// requestJSON 发送经过超时和安全重试封装的 N9E 请求，并可解码响应 JSON。
func (b *Backend) requestJSON(ctx context.Context, method, path string, body []byte, output interface{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	baseURL := strings.TrimRight(strings.TrimSpace(b.config.N9E.N9eURL), "/")
	if baseURL == "" {
		return fmt.Errorf("N9E API URL is empty")
	}
	headers := make(http.Header)
	headers.Set("Content-Type", "application/json")
	headers.Set("X-User-Token", b.config.N9E.N9eTOKEN)
	_, response, err := b.http.DoJSON(ctx, method, baseURL+path, body, headers, true)
	if err != nil {
		return err
	}
	if output != nil && len(response) > 0 {
		if err := json.Unmarshal(response, output); err != nil {
			return fmt.Errorf("decode N9E response failed (%T)", err)
		}
	}
	return nil
}

var _ ports.Backend = (*Backend)(nil)

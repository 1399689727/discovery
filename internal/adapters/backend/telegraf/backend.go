// 文件功能：编排 Telegraf 后端命令并管理 systemd 服务及受管资源。
package telegraf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"discovery/internal/app/ports"
	"discovery/internal/config"
	"discovery/internal/domain"
	"discovery/internal/platform/httpclient"
	linuxplatform "discovery/internal/platform/linux"
)

const telegrafUnit = "telegraf.service"

// Backend 保存 Telegraf 后端运行所需配置、外部适配器和可注入等待函数。
type Backend struct {
	config              config.Config
	http                httpclient.Client
	services            ServiceManager
	wait                func(time.Duration)
	probe               func(context.Context, middleware) error
	redisPasswordReader func(context.Context, middleware) (string, error)
}

// ServiceManager 定义 Telegraf 状态检查和重启所需的最小能力。
type ServiceManager interface {
	IsActive(context.Context, string) (bool, error)
	Restart(context.Context, string) error
}

type dbaRequest struct {
	IP    string         `json:"ip"`
	Etcd  string         `json:"etcd"`
	Ports map[int]string `json:"ports"`
}

type dbaRegisterResponse struct {
	Data      map[int]portTag `json:"data"`
	Code      int             `json:"code"`
	IsSuccess bool            `json:"is_success"`
	Message   string          `json:"message"`
}

type dbaDeregisterResponse struct {
	Code      int    `json:"code"`
	IsSuccess bool   `json:"is_success"`
	Message   string `json:"message"`
}

type portTag struct {
	Cluster      string `json:"cluster"`
	BusinessUnit string `json:"bu"`
	Important    int    `json:"important"`
}

type middleware struct {
	ID           string
	Host         string
	Port         int
	Category     string
	Cluster      string
	BusinessUnit string
	Important    string
	Username     string
	Password     string
}

// New 创建注入 HTTP 客户端和 Linux systemd 管理器的 Telegraf 后端。
func New(cfg config.Config, client httpclient.Client, services ServiceManager) *Backend {
	return &Backend{config: cfg, http: client, services: services}
}

// Name 返回后端名称。
func (b *Backend) Name() string { return "Prometheus/Telegraf" }

// Query 仅检查 Telegraf systemd 服务状态。
func (b *Backend) Query(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	active, err := b.serviceActive(ctx)
	if err != nil {
		return err
	}
	if !active {
		return fmt.Errorf("systemd unit %s is not active", telegrafUnit)
	}
	return nil
}

// Update 预检新增服务后登记 DBA，并重建当前完整服务快照的 Telegraf 配置。
func (b *Backend) Update(ctx context.Context, snapshot domain.Snapshot, delta map[string]int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(delta) == 0 {
		return nil
	}
	return b.apply(ctx, snapshot, delta, false)
}

// Apply 将完整快照作为强制更新输入，包含空快照清理配置的情形。
func (b *Backend) Apply(ctx context.Context, snapshot domain.Snapshot) error {
	return b.apply(ctx, snapshot, snapshotPorts(snapshot), true)
}

// apply 将服务快照应用到 DBA 和 Telegraf。
func (b *Backend) apply(ctx context.Context, snapshot domain.Snapshot, registration map[string]int, probeAll bool) error {
	// ctx 控制本次应用流程的取消和超时。
	// snapshot 是当前完整发现快照，用于生成 Telegraf 配置。
	// registration 是提交给 DBA 的服务 ID 到监控端口映射。
	// probeAll 为 true 时探测 snapshot 中的全部服务；为 false 时只探测 registration 中的服务。
	// 读取已有标签，供完整快照中的服务配置复用。
	tags, err := b.loadTags(ctx)
	if err != nil {
		return err
	}
	// 按完整快照构造 Telegraf 服务项，同时收集不阻断流程的告警。
	services, warnings, err := b.buildMiddlewares(ctx, snapshot, snapshotPorts(snapshot), tags)
	if err != nil {
		return serviceWarningsError(warnings, err)
	}
	// 普通更新只探测新增服务；强制应用时探测完整快照。
	probeWarnings, err := b.validateServices(ctx, services, registration, probeAll)
	warnings = append(warnings, probeWarnings...)
	if err != nil {
		return serviceWarningsError(warnings, err)
	}
	// 在修改 DBA 状态前确认配置模板可渲染且目标文件可写。
	if _, err := renderConfig(services); err != nil {
		return err
	}
	if err := b.preflightOutputFiles(ctx); err != nil {
		return err
	}
	// 将本次端口登记到 DBA，并把返回的新标签合并到本地缓存。
	newTags, err := b.register(ctx, registration)
	if err != nil {
		return err
	}
	for port, tag := range newTags {
		tags[port] = tag
	}
	applyPortTags(services, tags)
	// 只缓存当前完整快照正在使用的端口标签，清除缓存中已不活跃的端口。
	activeTags := make(map[int]portTag, len(services))
	for _, service := range services {
		if tag, ok := tags[service.Port]; ok {
			activeTags[service.Port] = tag
		}
	}
	// 先写入标签缓存，再将带有最新标签的完整服务配置写到 Telegraf 配置文件。
	if err := b.writeTags(ctx, activeTags); err != nil {
		return err
	}
	content, err := renderConfig(services)
	if err != nil {
		return err
	}
	if err := b.writeConfig(ctx, content); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// 重启并检查 Telegraf；已有探测告警随返回错误一起报告，已完成的变更不会回滚。
	return serviceWarningsError(warnings, b.restartAndCheck(ctx))
}

// Clean 删除 Discovery 专用 Telegraf 配置、重启服务并按旧请求格式注销空端口映射。
func (b *Backend) Clean(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var failures []string
	path := strings.TrimSpace(b.config.Telegraf.PromeTelegrafConf)
	if path == "" {
		failures = append(failures, "Telegraf config path is empty")
	} else if err := os.RemoveAll(path); err != nil {
		failures = append(failures, "remove Telegraf config: "+err.Error())
	}
	if err := b.restartAndCheck(ctx); err != nil {
		failures = append(failures, "restart Telegraf after cleanup: "+err.Error())
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := b.deregisterEmpty(ctx); err != nil {
		failures = append(failures, "DBA deregister: "+err.Error())
	}
	if len(failures) != 0 {
		return errors.New(strings.Join(failures, "; "))
	}
	return nil
}

// Delete 清理 Discovery 管理的 Telegraf 配置并发送旧格式 DBA 注销请求。
func (b *Backend) Delete(ctx context.Context) error { return b.Clean(ctx) }

// serviceActive 查询 Telegraf systemd unit 状态。
func (b *Backend) serviceActive(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if b.services == nil {
		return false, fmt.Errorf("Telegraf service manager is not configured")
	}
	return b.services.IsActive(ctx, telegrafUnit)
}

// restartAndCheck 重启 Telegraf 并确认服务恢复运行。
func (b *Backend) restartAndCheck(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if b.services == nil {
		return fmt.Errorf("Telegraf service manager is not configured")
	}
	if err := b.services.Restart(ctx, telegrafUnit); err != nil {
		return err
	}
	active, err := b.serviceActive(ctx)
	if err != nil {
		return err
	}
	if !active {
		return fmt.Errorf("systemd unit %s is not active after restart", telegrafUnit)
	}
	return nil
}

// buildMiddlewares 将完整发现快照整理为稳定的 Telegraf 服务配置。
func (b *Backend) buildMiddlewares(ctx context.Context, snapshot domain.Snapshot, ports map[string]int, tags map[int]portTag) ([]middleware, []error, error) {
	ids := make([]string, 0, len(snapshot))
	for id := range snapshot {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	used := map[int]struct{}{}
	result := make([]middleware, 0, len(ids))
	var warnings []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return nil, warnings, err
		}
		service, ok := snapshot[id]
		if !ok {
			continue
		}
		port := ports[id]
		if port <= 0 {
			port = service.MonitorPort
		}
		if port <= 0 {
			continue
		}
		if _, duplicate := used[port]; duplicate {
			continue
		}
		used[port] = struct{}{}
		name := service.Name
		if name == "" {
			name = serviceNameFromID(id)
		}
		tag, found := tags[port]
		if !found {
			tag = portTag{Cluster: "unknown", BusinessUnit: "unknown", Important: 99}
		}
		item := middleware{ID: id, Host: b.config.App.IP, Port: port, Category: name, Cluster: tag.Cluster, BusinessUnit: tag.BusinessUnit, Important: strconv.Itoa(tag.Important)}
		username, password, hasCredentials, credentialErr := serviceCredentials(b.config, name)
		if credentialErr != nil {
			return nil, warnings, credentialErr
		}
		if hasCredentials {
			item.Username, item.Password = username, password
		}
		if name == "redis-server" || name == "codis-server" {
			password, passErr := b.readRedisPassword(ctx, item)
			if passErr != nil {
				if ctx.Err() != nil {
					return nil, warnings, ctx.Err()
				}
				warnings = append(warnings, fmt.Errorf("Redis port %d password lookup failed: %w", port, passErr))
			} else {
				item.Password = password
			}
		}
		if item.Cluster == "" {
			item.Cluster = "unknown"
		}
		if item.BusinessUnit == "" {
			item.BusinessUnit = "unknown"
		}
		result = append(result, item)
	}
	return result, warnings, nil
}

// validateServices 探测普通更新的新增服务，Redis 探测失败时记录告警并继续应用配置。
func (b *Backend) validateServices(ctx context.Context, services []middleware, registration map[string]int, probeAll bool) ([]error, error) {
	var warnings []error
	for _, service := range services {
		if err := ctx.Err(); err != nil {
			return warnings, err
		}
		if !probeAll {
			if _, shouldProbe := registration[service.ID]; !shouldProbe {
				continue
			}
		}
		if err := checkService(ctx, b, service); err != nil {
			validationErr := fmt.Errorf("validate %s port %d failed: %w", service.Category, service.Port, err)
			if service.Category == "redis-server" || service.Category == "codis-server" {
				if ctx.Err() != nil {
					return warnings, ctx.Err()
				}
				warnings = append(warnings, validationErr)
				continue
			}
			return warnings, validationErr
		}
	}
	return warnings, nil
}

// serviceWarningsError 返回可报告的 Redis 探测告警，并保留后续应用失败的错误原因。
func serviceWarningsError(warnings []error, cause error) error {
	if len(warnings) == 0 {
		return cause
	}
	return serviceWarningError{warnings: warnings, cause: cause}
}

// serviceWarningError 保存不阻止配置应用的 Redis 告警和最终应用错误。
type serviceWarningError struct {
	warnings []error
	cause    error
}

// Error 返回所有 Redis 告警及可能发生的配置应用错误。
func (e serviceWarningError) Error() string {
	messages := make([]string, 0, len(e.warnings)+1)
	for _, warning := range e.warnings {
		messages = append(messages, warning.Error())
	}
	if e.cause != nil {
		messages = append(messages, e.cause.Error())
	}
	return strings.Join(messages, "; ")
}

// Unwrap 保留最终配置应用错误的判断能力。
func (e serviceWarningError) Unwrap() error { return e.cause }

// applyPortTags 合并 DBA 返回的端口标签，缺少标签时保留明确的默认值。
func applyPortTags(services []middleware, tags map[int]portTag) {
	for index := range services {
		tag, ok := tags[services[index].Port]
		if !ok {
			continue
		}
		services[index].Cluster = tag.Cluster
		services[index].BusinessUnit = tag.BusinessUnit
		services[index].Important = strconv.Itoa(tag.Important)
		if services[index].Cluster == "" {
			services[index].Cluster = "unknown"
		}
		if services[index].BusinessUnit == "" {
			services[index].BusinessUnit = "unknown"
		}
	}
}

// snapshotPorts 转换快照为历史和 DBA 接口共用的 ID 到端口映射。
func snapshotPorts(snapshot domain.Snapshot) map[string]int {
	ports := make(map[string]int, len(snapshot))
	for id, service := range snapshot {
		if service.MonitorPort > 0 {
			ports[id] = service.MonitorPort
		}
	}
	return ports
}

// serviceNameFromID 从 PID:::service 格式的历史键提取服务名称。
func serviceNameFromID(id string) string {
	parts := strings.SplitN(id, ":::", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return id
}

var _ linuxplatform.ServiceManager = (ServiceManager)(nil)
var _ ports.Backend = (*Backend)(nil)

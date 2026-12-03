// 文件功能：实现 DBA 端口登记、Telegraf 配置生成、服务管理及受管资源清理。
package telegraf

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"time"

	"discovery/internal/config"
	"discovery/internal/domain"
	"discovery/internal/platform/httpclient"
	linuxplatform "discovery/internal/platform/linux"

	"github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	zk "github.com/samuel/go-zookeeper/zk"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

const telegrafUnit = "telegraf.service"

// Backend 保存 Telegraf 后端运行所需配置、外部适配器和可注入等待函数。
type Backend struct {
	Config   config.Config
	HTTP     httpclient.Client
	Services ServiceManager
	Wait     func(time.Duration)
	Probe    func(middleware) error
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
	return &Backend{Config: cfg, HTTP: client, Services: services}
}

// Name 返回后端名称。
func (b *Backend) Name() string { return "Prometheus/Telegraf" }

// Query 仅检查 Telegraf systemd 服务状态。
func (b *Backend) Query() error {
	active, err := b.serviceActive()
	if err != nil {
		return err
	}
	if !active {
		return fmt.Errorf("systemd unit %s is not active", telegrafUnit)
	}
	return nil
}

// Update 将新增端口登记到 DBA，验证服务并写入增量 Telegraf 配置。
func (b *Backend) Update(snapshot domain.Snapshot, delta map[string]int) error {
	tags, err := b.register(delta)
	if err != nil {
		return err
	}
	services, err := b.buildMiddlewares(snapshot, delta, tags)
	if err != nil {
		return err
	}
	content, err := renderConfig(services)
	if err != nil {
		return err
	}
	if err := b.writeConfig(content); err != nil {
		return err
	}
	return b.restartAndCheck()
}

// Clean 删除 Discovery 专用 Telegraf 配置、重启服务并按旧请求格式注销空端口映射。
func (b *Backend) Clean() error {
	var failures []string
	path := strings.TrimSpace(b.Config.Telegraf.PromeTelegrafConf)
	if path == "" {
		failures = append(failures, "Telegraf config path is empty")
	} else if err := os.RemoveAll(path); err != nil {
		failures = append(failures, "remove Telegraf config: "+err.Error())
	}
	if err := b.restartAndCheck(); err != nil {
		failures = append(failures, "restart Telegraf after cleanup: "+err.Error())
	}
	if err := b.deregisterEmpty(); err != nil {
		failures = append(failures, "DBA deregister: "+err.Error())
	}
	if len(failures) != 0 {
		return errors.New(strings.Join(failures, "; "))
	}
	return nil
}

// Apply 将完整服务快照作为强制更新输入应用到后端。
func (b *Backend) Apply(snapshot domain.Snapshot) error {
	return b.Update(snapshot, snapshotPorts(snapshot))
}

// Delete 清理 Discovery 管理的 Telegraf 配置并发送旧格式 DBA 注销请求。
func (b *Backend) Delete() error { return b.Clean() }

// serviceActive 查询 Telegraf systemd unit 状态。
func (b *Backend) serviceActive() (bool, error) {
	if b.Services == nil {
		return false, fmt.Errorf("Telegraf service manager is not configured")
	}
	return b.Services.IsActive(context.Background(), telegrafUnit)
}

// restartAndCheck 重启 Telegraf 并确认服务恢复运行。
func (b *Backend) restartAndCheck() error {
	if b.Services == nil {
		return fmt.Errorf("Telegraf service manager is not configured")
	}
	if err := b.Services.Restart(context.Background(), telegrafUnit); err != nil {
		return err
	}
	active, err := b.serviceActive()
	if err != nil {
		return err
	}
	if !active {
		return fmt.Errorf("systemd unit %s is not active after restart", telegrafUnit)
	}
	return nil
}

// register 按旧 DBA 协议提交增量端口并取得端口标签。
func (b *Backend) register(delta map[string]int) (map[int]portTag, error) {
	ports := make(map[int]string, len(delta))
	for id, port := range delta {
		if port > 0 {
			ports[port] = id
		}
	}
	request := dbaRequest{IP: b.Config.App.IP, Etcd: b.Config.Telegraf.EtcdLocation, Ports: ports}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode DBA register request failed")
	}
	var response dbaRegisterResponse
	if err := b.dbaRequest("/api/v1/public/discovery/", body, &response); err != nil {
		return nil, fmt.Errorf("DBA register request failed: %w", err)
	}
	if response.Code != http.StatusOK {
		return nil, fmt.Errorf("DBA register returned code %d", response.Code)
	}
	if response.Data == nil {
		response.Data = map[int]portTag{}
	}
	if err := b.writeTags(response.Data); err != nil {
		return nil, err
	}
	return response.Data, nil
}

// deregisterEmpty 使用旧实现的空 ports 映射注销当前主机。
func (b *Backend) deregisterEmpty() error {
	body, err := json.Marshal(dbaRequest{IP: b.Config.App.IP, Etcd: b.Config.Telegraf.EtcdLocation, Ports: map[int]string{}})
	if err != nil {
		return fmt.Errorf("encode DBA deregister request failed")
	}
	var response dbaDeregisterResponse
	if err := b.dbaRequest("/api/v1/public/deregister_discovery/", body, &response); err != nil {
		return err
	}
	if response.Code != http.StatusOK {
		return fmt.Errorf("DBA deregister returned code %d", response.Code)
	}
	return nil
}

// dbaRequest 通过带认证的可重试 HTTP 客户端访问 DBA 接口。
func (b *Backend) dbaRequest(path string, body []byte, result interface{}) error {
	base := strings.TrimRight(strings.TrimSpace(b.Config.App.DBAURL), "/")
	if base == "" {
		return fmt.Errorf("DBA URL is empty")
	}
	endpoint := base + path
	headers := make(http.Header)
	headers.Set("Content-Type", "application/json")
	headers.Set("Authorization", "Token "+b.Config.App.DBATOKEN)
	_, data, err := b.HTTP.DoJSON(context.Background(), http.MethodPost, endpoint, body, headers, true)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode DBA response failed (%T)", err)
	}
	return nil
}

// writeTags 将 DBA 返回的端口标签以原 JSON 格式保存到本地缓存文件。
func (b *Backend) writeTags(tags map[int]portTag) error {
	path := strings.TrimSpace(b.Config.App.PidServiceTagFile)
	if path == "" {
		return nil
	}
	data, err := json.MarshalIndent(tags, "", " ")
	if err != nil {
		return fmt.Errorf("encode port tags failed")
	}
	if err := atomicWrite(path, data, 0644); err != nil {
		return fmt.Errorf("write port tag cache failed: %w", err)
	}
	return nil
}

// buildMiddlewares 将新增服务端口和 DBA 标签整理为稳定的服务检查列表。
func (b *Backend) buildMiddlewares(snapshot domain.Snapshot, delta map[string]int, tags map[int]portTag) ([]middleware, error) {
	ids := make([]string, 0, len(delta))
	for id := range delta {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	used := map[int]struct{}{}
	result := make([]middleware, 0, len(ids))
	for _, id := range ids {
		service, ok := snapshot[id]
		if !ok {
			continue
		}
		port := delta[id]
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
		item := middleware{Host: b.Config.App.IP, Port: port, Category: name, Cluster: tag.Cluster, BusinessUnit: tag.BusinessUnit, Important: strconv.Itoa(tag.Important)}
		item.Username, item.Password, _ = configuredCredentials(b.Config, name)
		if name == "redis-server" || name == "codis-server" {
			password, passErr := redisPassword(item)
			if passErr != nil {
				return nil, passErr
			}
			item.Password = password
		}
		if item.Cluster == "" {
			item.Cluster = "unknown"
		}
		if item.BusinessUnit == "" {
			item.BusinessUnit = "unknown"
		}
		if err := checkService(b, item); err != nil {
			return nil, fmt.Errorf("validate %s port %d failed: %w", name, port, err)
		}
		result = append(result, item)
	}
	return result, nil
}

// checkService 按服务协议执行连通性与适用的应用层探测。
func checkService(b *Backend, service middleware) error {
	if b.Probe != nil {
		return b.Probe(service)
	}
	address := net.JoinHostPort(service.Host, strconv.Itoa(service.Port))
	if err := retryProbe(b.Wait, func() error {
		connection, err := net.DialTimeout("tcp", address, 5*time.Second)
		if err != nil {
			return err
		}
		return connection.Close()
	}); err != nil {
		return err
	}
	switch service.Category {
	case "mysqld":
		return retryProbe(b.Wait, func() error {
			if err := mysqlPing(context.Background(), address, service.Username, service.Password); err != nil {
				return fmt.Errorf("MySQL ping failed")
			}
			return nil
		})
	case "redis-server", "codis-server":
		return retryProbe(b.Wait, func() error {
			if err := redisPing(context.Background(), address, service.Password); err != nil {
				return fmt.Errorf("Redis ping failed")
			}
			return nil
		})
	case "mongod":
		return retryProbe(b.Wait, func() error {
			if err := mongoPing(context.Background(), address, service.Username, service.Password); err != nil {
				return fmt.Errorf("MongoDB ping failed")
			}
			return nil
		})
	case "zookeeper":
		return retryProbe(b.Wait, func() error { return zookeeperCheck(address) })
	}
	endpoint := serviceProbeURL(service)
	if endpoint == "" {
		return nil
	}
	return retryProbe(b.Wait, func() error {
		client := &http.Client{Timeout: 5 * time.Second}
		request, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		if username, password, ok := credentials(b.Config, service.Category); ok {
			request.SetBasicAuth(username, password)
		}
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode < 200 || response.StatusCode >= 400 {
			return fmt.Errorf("service endpoint returned status %d", response.StatusCode)
		}
		return nil
	})
}

// serviceProbeURL 返回旧实现使用的 HTTP exporter 或管理 API 探测地址。
func serviceProbeURL(service middleware) string {
	var path string
	switch service.Category {
	case "nacos":
		path = "/actuator/prometheus"
	case "canal-server", "etcd", "kafka_exporter":
		path = "/metrics"
	case "beam.smp":
		path = "/api/overview"
	case "es":
		path = "/_cat/nodes"
	default:
		return ""
	}
	return "http://" + net.JoinHostPort(service.Host, strconv.Itoa(service.Port)) + path
}

// credentials 从配置中解析需要 HTTP Basic Auth 的服务凭据。
func credentials(cfg config.Config, category string) (string, string, bool) {
	username, password, ok := configuredCredentials(cfg, category)
	return username, password, ok
}

// configuredCredentials 按当前配置格式解析服务用户名和密码。
func configuredCredentials(cfg config.Config, category string) (string, string, bool) {
	var value string
	switch category {
	case "mysqld":
		value = cfg.Telegraf.MyUserPwd
	case "mongod":
		value = cfg.Telegraf.MgoUserPwd
	case "beam.smp":
		value = cfg.Telegraf.RabbitUserPwd
	case "es":
		value = cfg.Telegraf.ESUserPwd
	default:
		return "", "", false
	}
	parts := strings.SplitN(value, ":::", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// redisPassword 从 Redis 配置文件中读取 requirepass，未配置密码时返回空值。
func redisPassword(service middleware) (string, error) {
	paths := []string{fmt.Sprintf("/etc/redis_%d.conf", service.Port)}
	if service.Category == "codis-server" {
		matches, _ := filepath.Glob("/data0/codis*/*/redis*.conf")
		for _, match := range matches {
			if strings.Contains(filepath.Base(match), strconv.Itoa(service.Port)) {
				paths = append([]string{match}, paths...)
				break
			}
		}
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("read Redis configuration failed (%T)", err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == "requirepass" {
				return strings.Trim(fields[1], "\"'"), nil
			}
		}
		return "", nil
	}
	return "", nil
}

// retryProbe 首次探测失败后等待三秒，并且只重试一次。
func retryProbe(wait func(time.Duration), probe func() error) error {
	if err := probe(); err == nil {
		return nil
	} else {
		if wait == nil {
			wait = time.Sleep
		}
		wait(3 * time.Second)
		if retryErr := probe(); retryErr != nil {
			return retryErr
		}
	}
	return nil
}

// renderConfig 依据固定服务清单生成 Telegraf TOML，凭据仅写入受管配置文件。
func renderConfig(services []middleware) ([]byte, error) {
	const source = `# Discovery managed Telegraf inputs
{{range .}}
[[inputs.net_response]]
  protocol = "tcp"
  address = {{quote (address .)}}
  [inputs.net_response.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{if eq .Category "mysqld"}}
[[inputs.mysql]]
  servers = [{{quote (mysqlDSN .)}}]
  metric_version = 2
  table_schema_databases = []
  gather_process_list = true
  gather_slave_status = true
  gather_global_variables = true
  [inputs.mysql.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{else if or (eq .Category "redis-server") (eq .Category "codis-server")}}
[[inputs.redis]]
  servers = [{{quote (redisDSN .)}}]
  [inputs.redis.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{else if eq .Category "redis-sentinel"}}
[[inputs.redis_sentinel]]
  servers = [{{quote (address .)}}]
  [inputs.redis_sentinel.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{else if eq .Category "mongod"}}
[[inputs.mongodb]]
  servers = [{{quote (mongoDSN .)}}]
  [inputs.mongodb.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{else if eq .Category "beam.smp"}}
[[inputs.rabbitmq]]
  url = {{quote (httpBase .)}}
  username = {{quote .Username}}
  password = {{quote .Password}}
  [inputs.rabbitmq.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{else if or (eq .Category "kafka_exporter") (eq .Category "nacos") (eq .Category "etcd") (eq .Category "canal-server")}}
[[inputs.prometheus]]
  urls = [{{quote (serviceProbeURL .)}}]
  [inputs.prometheus.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{else if eq .Category "zookeeper"}}
[[inputs.zookeeper]]
  servers = [{{quote (address .)}}]
  [inputs.zookeeper.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{else if eq .Category "es"}}
[[inputs.elasticsearch]]
  servers = [{{quote (elasticDSN .)}}]
  [inputs.elasticsearch.tags]
    db_important = {{quote .Important}}
    db_category = {{quote .Category}}
    db_cluster = {{quote .Cluster}}
    db_business_unit = {{quote .BusinessUnit}}
{{end}}
{{end}}`
	funcs := template.FuncMap{
		"quote":    func(value string) string { return strconv.Quote(value) },
		"address":  func(item middleware) string { return net.JoinHostPort(item.Host, strconv.Itoa(item.Port)) },
		"httpBase": func(item middleware) string { return "http://" + net.JoinHostPort(item.Host, strconv.Itoa(item.Port)) },
		"mysqlDSN": func(item middleware) string {
			cfg := mysql.Config{User: item.Username, Passwd: item.Password, Net: "tcp", Addr: net.JoinHostPort(item.Host, strconv.Itoa(item.Port)), Params: map[string]string{"tls": "false"}}
			return cfg.FormatDSN()
		},
		"redisDSN": func(item middleware) string {
			return "tcp://" + url.UserPassword("", item.Password).String() + "@" + net.JoinHostPort(item.Host, strconv.Itoa(item.Port))
		},
		"mongoDSN": func(item middleware) string {
			return "mongodb://" + url.UserPassword(item.Username, item.Password).String() + "@" + net.JoinHostPort(item.Host, strconv.Itoa(item.Port)) + "/?connect=direct"
		},
		"elasticDSN": func(item middleware) string {
			return "http://" + url.UserPassword(item.Username, item.Password).String() + "@" + net.JoinHostPort(item.Host, strconv.Itoa(item.Port))
		},
		"serviceProbeURL": serviceProbeURL,
	}
	parsed, err := template.New("telegraf").Funcs(funcs).Parse(source)
	if err != nil {
		return nil, fmt.Errorf("parse Telegraf template failed: %w", err)
	}
	var output bytes.Buffer
	if err := parsed.Execute(&output, services); err != nil {
		return nil, fmt.Errorf("render Telegraf configuration failed: %w", err)
	}
	return output.Bytes(), nil
}

// writeConfig 在替换配置文件前先写入同目录临时文件。
func (b *Backend) writeConfig(content []byte) error {
	path := strings.TrimSpace(b.Config.Telegraf.PromeTelegrafConf)
	if path == "" {
		return fmt.Errorf("Telegraf config path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create Telegraf config directory failed: %w", err)
	}
	if err := atomicWrite(path, content, 0644); err != nil {
		return fmt.Errorf("write Telegraf config failed: %w", err)
	}
	return nil
}

// atomicWrite 使用同目录临时文件和 rename 原子替换受管文件。
func atomicWrite(path string, content []byte, mode os.FileMode) error {
	directory := filepath.Dir(path)
	file, err := os.CreateTemp(directory, ".discovery-*")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Chmod(mode); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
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

// mysqlPing 使用配置凭据验证 MySQL 是否能够建立数据库连接。
func mysqlPing(ctx context.Context, address, user, password string) error {
	config := mysql.Config{User: user, Passwd: password, Net: "tcp", Addr: address, DBName: "information_schema", Timeout: 5 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}
	dsn := config.FormatDSN()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	return db.PingContext(ctx)
}

// redisPing 使用配置凭据执行 Redis PING。
func redisPing(ctx context.Context, address, password string) error {
	client := redis.NewClient(&redis.Options{Addr: address, Password: password, DialTimeout: 5 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second})
	defer client.Close()
	return client.Ping(ctx).Err()
}

// mongoPing 使用配置凭据验证 MongoDB ping 命令。
func mongoPing(ctx context.Context, address, username, password string) error {
	uri := "mongodb://" + url.UserPassword(username, password).String() + "@" + address + "/?connect=direct&serverSelectionTimeoutMS=5000"
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	return client.Ping(ctx, readpref.Primary())
}

// zookeeperCheck 连接 ZooKeeper 并读取根节点子节点以确认服务可用。
func zookeeperCheck(address string) error {
	connection, _, err := zk.Connect([]string{address}, 5*time.Second)
	if err != nil {
		return err
	}
	defer connection.Close()
	_, _, err = connection.Children("/")
	return err
}

var _ linuxplatform.ServiceManager = (ServiceManager)(nil)

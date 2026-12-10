// 文件功能：解析服务凭据并执行 TCP、数据库与 HTTP 服务探测。
package telegraf

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"discovery/internal/config"

	"github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	zk "github.com/samuel/go-zookeeper/zk"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// checkService 按服务协议执行连通性与适用的应用层探测。
func checkService(ctx context.Context, b *Backend, service middleware) error {
	if b.probe != nil {
		return b.probe(ctx, service)
	}
	address := net.JoinHostPort(service.Host, strconv.Itoa(service.Port))
	switch service.Category {
	case "mysqld":
		return checkMySQL(ctx, b.wait, address, service)
	case "redis-server", "codis-server":
		return checkRedis(ctx, b.wait, address, service)
	case "mongod":
		return checkMongo(ctx, b.wait, address, service)
	case "zookeeper":
		return checkZooKeeper(ctx, b.wait, address)
	}
	if serviceProbeURL(service) == "" {
		return checkTCP(ctx, b.wait, address)
	}
	return checkHTTPService(ctx, b, service)
}

// checkTCP 用 context-aware dialer 验证服务 TCP 端口可连接。
func checkTCP(ctx context.Context, wait func(time.Duration), address string) error {
	return retryProbe(ctx, wait, func() error {
		connection, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", address)
		if err != nil {
			return err
		}
		return connection.Close()
	})
}

// checkMySQL 用显式配置的账号或匿名模式验证 MySQL 连通性。
func checkMySQL(ctx context.Context, wait func(time.Duration), address string, service middleware) error {
	return retryProbe(ctx, wait, func() error {
		if err := mysqlPing(ctx, address, service.Username, service.Password); err != nil {
			return fmt.Errorf("MySQL ping failed")
		}
		return nil
	})
}

// checkRedis 使用从匹配配置文件读取的密码验证 Redis 或 Codis 服务。
func checkRedis(ctx context.Context, wait func(time.Duration), address string, service middleware) error {
	return retryProbe(ctx, wait, func() error {
		if err := redisPing(ctx, address, service.Password); err != nil {
			return fmt.Errorf("Redis ping failed")
		}
		return nil
	})
}

// checkMongo 用配置账号或匿名模式执行 MongoDB ping。
func checkMongo(ctx context.Context, wait func(time.Duration), address string, service middleware) error {
	return retryProbe(ctx, wait, func() error {
		if err := mongoPing(ctx, address, service.Username, service.Password); err != nil {
			return fmt.Errorf("MongoDB ping failed")
		}
		return nil
	})
}

// checkZooKeeper 建立可取消的会话并读取根节点子项。
func checkZooKeeper(ctx context.Context, wait func(time.Duration), address string) error {
	return retryProbe(ctx, wait, func() error { return zookeeperCheck(ctx, address) })
}

// checkHTTPService 探测 HTTP 服务端点，可选 Basic Auth 凭据只从配置读取。
func checkHTTPService(ctx context.Context, b *Backend, service middleware) error {
	endpoint := serviceProbeURL(service)
	if endpoint == "" {
		return nil
	}
	return retryProbe(ctx, b.wait, func() error {
		client := b.http.HTTP
		if client == nil {
			client = &http.Client{Timeout: 5 * time.Second}
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		if service.Username != "" || service.Password != "" {
			request.SetBasicAuth(service.Username, service.Password)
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

// serviceCredentials 解析可选账号配置；空配置表示允许匿名探测，非空配置必须格式正确。
func serviceCredentials(cfg config.Config, category string) (string, string, bool, error) {
	key, value := "", ""
	switch category {
	case "mysqld":
		key = "MyUserPwd"
		value = cfg.Telegraf.MyUserPwd
	case "mongod":
		key = "MgoUserPwd"
		value = cfg.Telegraf.MgoUserPwd
	case "beam.smp":
		key = "RabbitUserPwd"
		value = cfg.Telegraf.RabbitUserPwd
	case "es":
		key = "ESUserPwd"
		value = cfg.Telegraf.ESUserPwd
	default:
		return "", "", false, nil
	}
	if strings.TrimSpace(value) == "" {
		return "", "", false, nil
	}
	parts := strings.SplitN(value, ":::", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
		return "", "", false, fmt.Errorf("invalid %s: expected username:::password", key)
	}
	return parts[0], parts[1], true, nil
}

// redisPassword 从 Redis 配置文件中读取 requirepass，未配置密码时返回空值。
func redisPassword(ctx context.Context, service middleware) (string, error) {
	return redisPasswordFromPaths(ctx, service, fmt.Sprintf("/etc/redis_%d.conf", service.Port), "/data0/codis*/*/redis*.conf")
}

// readRedisPassword 读取服务密码，并允许测试替换本机配置文件访问。
func (b *Backend) readRedisPassword(ctx context.Context, service middleware) (string, error) {
	if b.redisPasswordReader != nil {
		return b.redisPasswordReader(ctx, service)
	}
	return redisPassword(ctx, service)
}

// redisPasswordFromPaths 读取匹配端口的 Redis 配置；无 requirepass 表示允许匿名访问。
func redisPasswordFromPaths(ctx context.Context, service middleware, defaultPath, codisGlob string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	paths := []string{defaultPath}
	if service.Category == "codis-server" {
		matches, err := filepath.Glob(codisGlob)
		if err != nil {
			return "", fmt.Errorf("match Codis Redis config pattern failed: %w", err)
		}
		portMatches := make([]string, 0, 1)
		for _, match := range matches {
			if filenameHasPort(filepath.Base(match), service.Port) {
				portMatches = append(portMatches, match)
			}
		}
		if len(portMatches) > 1 {
			return "", fmt.Errorf("multiple Codis Redis config files match port %d", service.Port)
		}
		if len(portMatches) == 1 {
			paths = append([]string{portMatches[0]}, paths...)
		}
	}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("read Redis configuration failed (%T)", err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			if err := ctx.Err(); err != nil {
				return "", err
			}
			fields := strings.Fields(line)
			if len(fields) > 0 && strings.HasPrefix(fields[0], "#") {
				continue
			}
			if len(fields) > 0 && fields[0] == "requirepass" {
				if len(fields) < 2 {
					return "", fmt.Errorf("Redis requirepass directive has no value")
				}
				return strings.Trim(fields[1], "\"'"), nil
			}
		}
	}
	return "", nil
}

// filenameHasPort 判断文件名中是否以非数字边界完整包含目标端口。
func filenameHasPort(filename string, port int) bool {
	want := strconv.Itoa(port)
	for offset := 0; ; {
		index := strings.Index(filename[offset:], want)
		if index < 0 {
			return false
		}
		start := offset + index
		end := start + len(want)
		leftOK := start == 0 || filename[start-1] < '0' || filename[start-1] > '9'
		rightOK := end == len(filename) || filename[end] < '0' || filename[end] > '9'
		if leftOK && rightOK {
			return true
		}
		offset = end
		if offset >= len(filename) {
			return false
		}
	}
}

// retryProbe 首次探测失败后等待三秒，并且只重试一次。
func retryProbe(ctx context.Context, wait func(time.Duration), probe func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := probe(); err == nil {
		return ctx.Err()
	} else {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := waitContext(ctx, wait, 3*time.Second); err != nil {
			return err
		}
		if retryErr := probe(); retryErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return retryErr
		}
		return ctx.Err()
	}
}

// waitContext 等待探测重试间隔，并在调用方取消时提前返回。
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
func zookeeperCheck(ctx context.Context, address string) error {
	connection, _, err := zk.Connect([]string{address}, 5*time.Second)
	if err != nil {
		return err
	}
	result := make(chan error, 1)
	go func() {
		_, _, err := connection.Children("/")
		result <- err
	}()
	select {
	case <-ctx.Done():
		connection.Close()
		return ctx.Err()
	case err := <-result:
		connection.Close()
		return err
	}
}

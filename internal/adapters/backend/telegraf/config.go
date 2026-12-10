// 文件功能：渲染 Telegraf 配置并以原子替换方式写入受管文件。
package telegraf

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/go-sql-driver/mysql"
)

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
func (b *Backend) writeConfig(ctx context.Context, content []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path := strings.TrimSpace(b.config.Telegraf.PromeTelegrafConf)
	if path == "" {
		return fmt.Errorf("Telegraf config path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create Telegraf config directory failed: %w", err)
	}
	if err := atomicWrite(ctx, path, content, 0644); err != nil {
		return fmt.Errorf("write Telegraf config failed: %w", err)
	}
	return nil
}

// preflightOutputFiles 在远程 DBA 登记前确认受管文件目录可写。
func (b *Backend) preflightOutputFiles(ctx context.Context) error {
	paths := []struct {
		name     string
		path     string
		required bool
	}{
		{name: "Telegraf config", path: strings.TrimSpace(b.config.Telegraf.PromeTelegrafConf), required: true},
		{name: "port tag cache", path: strings.TrimSpace(b.config.App.PidServiceTagFile)},
	}
	for _, target := range paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		if target.path == "" {
			if target.required {
				return fmt.Errorf("%s path is empty", target.name)
			}
			continue
		}
		if info, err := os.Lstat(target.path); err == nil && !info.Mode().IsRegular() {
			return fmt.Errorf("%s path is not a regular file", target.name)
		} else if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("inspect %s path failed: %w", target.name, err)
		}
		directory := filepath.Dir(target.path)
		if err := os.MkdirAll(directory, 0755); err != nil {
			return fmt.Errorf("create %s directory failed: %w", target.name, err)
		}
		file, err := os.CreateTemp(directory, ".discovery-preflight-*")
		if err != nil {
			return fmt.Errorf("check %s path failed: %w", target.name, err)
		}
		tempPath := file.Name()
		if err := file.Close(); err != nil {
			_ = os.Remove(tempPath)
			return fmt.Errorf("close %s preflight file failed: %w", target.name, err)
		}
		if err := os.Remove(tempPath); err != nil {
			return fmt.Errorf("remove %s preflight file failed: %w", target.name, err)
		}
	}
	return nil
}

// atomicWrite 使用同目录临时文件和 rename 原子替换受管文件。
func atomicWrite(ctx context.Context, path string, content []byte, mode os.FileMode) error {
	if err := ctx.Err(); err != nil {
		return err
	}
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
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

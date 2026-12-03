// 文件功能：加载并校验 Discovery 的 INI 运行配置。
package config

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/go-ini/ini"
)

// Config 保存所有运行期配置，加载后由调用方只读传递。
type Config struct {
	App      AppConfig
	N9E      N9EConfig
	Telegraf TelegrafConfig
}

// AppConfig 保存服务发现与通用后端配置。
type AppConfig struct {
	Netstat           string
	JavaNetstat       string
	JAVAFeature       string
	Feishu            string
	TimeFormat        string
	IP                string
	SwitchOn          string
	DBAURL            string
	DBATOKEN          string
	PidServiceHisFile string
	PidServiceTagFile string
}

// N9EConfig 保存 N9E API 和受管理文件配置。
type N9EConfig struct {
	N9eURL            string
	N9eTOKEN          string
	N9eAGENT          string
	N9eFREQUENCE      int
	N9eManualBranches string
	N9eBranches       string
	N9eDBID           string
	N9ePATH           string
}

// TelegrafConfig 保存 Telegraf 配置路径和服务连接凭据。
type TelegrafConfig struct {
	MyUserPwd         string
	MgoUserPwd        string
	RabbitUserPwd     string
	ESUserPwd         string
	PromeTelegrafConf string
	EtcdLocation      string
}

// Load 从指定路径加载 INI 并验证后端开关及关键路径。
func Load(path string) (Config, error) {
	file, err := ini.Load(path)
	if err != nil {
		return Config{}, fmt.Errorf("load configuration %q failed (%T)", path, err)
	}
	var cfg Config
	sections := []struct {
		name   string
		target interface{}
	}{{name: "app", target: &cfg.App}, {name: "n9e", target: &cfg.N9E}, {name: "pro", target: &cfg.Telegraf}}
	for _, section := range sections {
		if err := file.Section(section.name).MapTo(section.target); err != nil {
			return Config{}, fmt.Errorf("parse configuration section [%s] failed (%T)", section.name, err)
		}
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate 检查后端选择和执行发现所必需的配置项。
func (c Config) Validate() error {
	switchOn := strings.ToLower(strings.TrimSpace(c.App.SwitchOn))
	switch switchOn {
	case "n9e", "prom", "both":
	default:
		return fmt.Errorf("configuration key app.SwitchOn must be n9e, prom, or both")
	}
	if strings.TrimSpace(c.App.PidServiceHisFile) == "" {
		return fmt.Errorf("configuration key app.PidServiceHisFile is required")
	}
	if !safeAbsolutePath(c.App.PidServiceHisFile) {
		return fmt.Errorf("configuration key app.PidServiceHisFile must be an absolute non-root path")
	}
	if strings.TrimSpace(c.App.PidServiceTagFile) != "" && !safeAbsolutePath(c.App.PidServiceTagFile) {
		return fmt.Errorf("configuration key app.PidServiceTagFile must be an absolute non-root path")
	}
	if strings.TrimSpace(c.App.IP) == "" {
		return fmt.Errorf("configuration key app.IP is required")
	}
	if strings.TrimSpace(c.App.Netstat) == "" || strings.TrimSpace(c.App.JavaNetstat) == "" {
		return fmt.Errorf("configuration keys app.Netstat and app.JavaNetstat are required")
	}
	if strings.TrimSpace(c.App.JAVAFeature) != "" {
		for _, item := range strings.Split(c.App.JAVAFeature, "|") {
			if strings.TrimSpace(item) == "" {
				continue
			}
			parts := strings.SplitN(item, ":", 2)
			if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
				return fmt.Errorf("configuration key app.JAVAFeature must use feature:service entries")
			}
		}
	}
	if switchOn == "n9e" || switchOn == "both" {
		if strings.TrimSpace(c.N9E.N9eURL) == "" {
			return fmt.Errorf("configuration key n9e.N9eURL is required")
		}
		if err := validateHTTPURL("n9e.N9eURL", c.N9E.N9eURL); err != nil {
			return err
		}
		if strings.TrimSpace(c.N9E.N9eTOKEN) == "" {
			return fmt.Errorf("configuration key n9e.N9eTOKEN is required")
		}
		if strings.TrimSpace(c.N9E.N9eAGENT) == "" {
			return fmt.Errorf("configuration key n9e.N9eAGENT is required")
		}
		if !safeAbsolutePath(c.N9E.N9eAGENT) {
			return fmt.Errorf("configuration key n9e.N9eAGENT must be an absolute non-root path")
		}
		if strings.TrimSpace(c.N9E.N9ePATH) == "" {
			return fmt.Errorf("configuration key n9e.N9ePATH is required")
		}
		if c.N9E.N9eFREQUENCE <= 0 {
			return fmt.Errorf("configuration key n9e.N9eFREQUENCE must be greater than zero")
		}
		if _, err := c.N9EServiceBranches(); err != nil {
			return err
		}
	}
	if switchOn == "prom" || switchOn == "both" {
		if strings.TrimSpace(c.App.DBAURL) == "" {
			return fmt.Errorf("configuration key app.DBAURL is required")
		}
		if err := validateHTTPURL("app.DBAURL", c.App.DBAURL); err != nil {
			return err
		}
		if strings.TrimSpace(c.App.DBATOKEN) == "" {
			return fmt.Errorf("configuration key app.DBATOKEN is required")
		}
		if strings.TrimSpace(c.Telegraf.PromeTelegrafConf) == "" {
			return fmt.Errorf("configuration key pro.PromeTelegrafConf is required")
		}
		if !safeAbsolutePath(c.Telegraf.PromeTelegrafConf) {
			return fmt.Errorf("configuration key pro.PromeTelegrafConf must be an absolute non-root path")
		}
		if strings.TrimSpace(c.Telegraf.EtcdLocation) == "" {
			return fmt.Errorf("configuration key pro.EtcdLocation is required")
		}
	}
	return nil
}

// validateHTTPURL 验证远端 API 地址具有受支持的 HTTP scheme 和主机。
func validateHTTPURL(key, raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return fmt.Errorf("configuration key %s must be an absolute HTTP or HTTPS URL", key)
	}
	return nil
}

// safeAbsolutePath 拒绝相对路径和文件系统根目录，避免意外扩大清理范围。
func safeAbsolutePath(raw string) bool {
	clean := filepath.Clean(strings.TrimSpace(raw))
	return filepath.IsAbs(clean) && clean != string(filepath.Separator)
}

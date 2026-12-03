// 文件功能：验证 INI 配置加载和后端选择校验。
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadAcceptsValidSwitches 验证支持的后端开关能从当前 INI 区段加载。
func TestLoadAcceptsValidSwitches(t *testing.T) {
	for _, switchOn := range []string{"n9e", "prom", "both"} {
		path := filepath.Join(t.TempDir(), "discovery.ini")
		data := "[app]\nIP=127.0.0.1\nSwitchOn=" + switchOn + "\nPidServiceHisFile=/tmp/history.json\nNetstat=scan\nJavaNetstat=java-scan\nDBAURL=https://dba.invalid\nDBATOKEN=placeholder\n" +
			"[n9e]\nN9eURL=https://n9e.invalid\nN9eTOKEN=placeholder\nN9eAGENT=/var/lib/n9e/port\nN9ePATH=db\nN9eFREQUENCE=30\nN9eBranches=mysqld:10\n" +
			"[pro]\nPromeTelegrafConf=/etc/telegraf/telegraf.d/discovery.conf\nEtcdLocation=local\n"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("Load(%s): %v", switchOn, err)
		}
		if cfg.App.SwitchOn != switchOn {
			t.Fatalf("SwitchOn = %q, want %q", cfg.App.SwitchOn, switchOn)
		}
	}
}

// TestValidateRejectsInvalidSwitch 验证非法后端开关报错且错误只包含配置键。
func TestValidateRejectsInvalidSwitch(t *testing.T) {
	cfg := Config{App: AppConfig{SwitchOn: "invalid", IP: "127.0.0.1", PidServiceHisFile: "/tmp/history.json"}}
	err := cfg.Validate()
	if err == nil || err.Error() != "configuration key app.SwitchOn must be n9e, prom, or both" {
		t.Fatalf("Validate() error = %v", err)
	}
}

// TestValidateReportsMissingConfigKeyWithoutValue 验证缺项错误指出键名且不回显配置值。
func TestValidateReportsMissingConfigKeyWithoutValue(t *testing.T) {
	cfg := Config{App: AppConfig{SwitchOn: "n9e", IP: "127.0.0.1", PidServiceHisFile: "/tmp/history.json", Netstat: "scan", JavaNetstat: "java-scan"}, N9E: N9EConfig{N9eTOKEN: "placeholder", N9eAGENT: "/var/lib/n9e/port", N9ePATH: "db", N9eFREQUENCE: 30}}
	err := cfg.Validate()
	if err == nil || err.Error() != "configuration key n9e.N9eURL is required" {
		t.Fatalf("Validate() error = %v", err)
	}
}

// TestValidateRejectsInvalidURLsAndManagedPaths 验证危险路径和非 HTTP 接口地址提前失败。
func TestValidateRejectsInvalidURLsAndManagedPaths(t *testing.T) {
	valid := Config{
		App:      AppConfig{SwitchOn: "prom", IP: "127.0.0.1", PidServiceHisFile: "/tmp/history.json", Netstat: "scan", JavaNetstat: "java-scan", DBAURL: "https://dba.invalid", DBATOKEN: "placeholder"},
		Telegraf: TelegrafConfig{PromeTelegrafConf: "/etc/telegraf/telegraf.d/discovery.conf", EtcdLocation: "local"},
	}
	checks := []struct {
		name string
		edit func(*Config)
		want string
	}{
		{name: "non-http DBA URL", edit: func(cfg *Config) { cfg.App.DBAURL = "file:///tmp/endpoint" }, want: "configuration key app.DBAURL must be an absolute HTTP or HTTPS URL"},
		{name: "root Telegraf path", edit: func(cfg *Config) { cfg.Telegraf.PromeTelegrafConf = "/" }, want: "configuration key pro.PromeTelegrafConf must be an absolute non-root path"},
		{name: "relative history path", edit: func(cfg *Config) { cfg.App.PidServiceHisFile = "history.json" }, want: "configuration key app.PidServiceHisFile must be an absolute non-root path"},
		{name: "malformed Java feature", edit: func(cfg *Config) { cfg.App.JAVAFeature = "feature-without-service" }, want: "configuration key app.JAVAFeature must use feature:service entries"},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			cfg := valid
			check.edit(&cfg)
			if err := cfg.Validate(); err == nil || err.Error() != check.want {
				t.Fatalf("Validate() error = %v, want %q", err, check.want)
			}
		})
	}
}

// TestLoadDoesNotExposeMalformedSecretConfigValue 验证字段类型错误不会回显配置内容。
func TestLoadDoesNotExposeMalformedSecretConfigValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "discovery.ini")
	data := "[app]\nIP=127.0.0.1\nSwitchOn=n9e\nPidServiceHisFile=/tmp/history.json\nNetstat=scan\nJavaNetstat=java-scan\n" +
		"[n9e]\nN9eURL=https://n9e.invalid\nN9eTOKEN=placeholder\nN9eAGENT=/var/lib/n9e/port\nN9eFREQUENCE=secret-value\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil || strings.Contains(err.Error(), "secret-value") {
		t.Fatalf("unexpected configuration error: %v", err)
	}
}

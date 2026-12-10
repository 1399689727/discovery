// 文件功能：验证命令行入口在参数和配置错误时提前失败。
package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"discovery/internal/config"
	"discovery/internal/platform/httpclient"
	linuxplatform "discovery/internal/platform/linux"
)

// TestRunRejectsInvalidCommandBeforeLoadingConfig 验证非法命令不继续读取配置。
func TestRunRejectsInvalidCommandBeforeLoadingConfig(t *testing.T) {
	var stderr bytes.Buffer
	code := run(context.Background(), []string{"invalid"}, t.TempDir()+"/absent.ini", &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "invalid command") || strings.Contains(stderr.String(), "absent.ini") {
		t.Fatalf("unexpected error output: %s", stderr.String())
	}
}

// TestBuildBackendsHonorsSwitchOrder 验证 n9e、prom 和 both 的后端选择顺序。
func TestBuildBackendsHonorsSwitchOrder(t *testing.T) {
	for _, test := range []struct {
		switchOn string
		want     []string
	}{
		{switchOn: "n9e", want: []string{"N9E v3"}},
		{switchOn: "prom", want: []string{"Prometheus/Telegraf"}},
		{switchOn: "both", want: []string{"N9E v3", "Prometheus/Telegraf"}},
	} {
		got := buildBackends(config.Config{App: config.AppConfig{SwitchOn: test.switchOn}}, httpclient.Client{}, linuxplatform.SystemdManager{})
		if len(got) != len(test.want) {
			t.Fatalf("SwitchOn=%s produced %d backends, want %d", test.switchOn, len(got), len(test.want))
		}
		for i, backend := range got {
			if backend.Name() != test.want[i] {
				t.Errorf("SwitchOn=%s backend[%d]=%q, want %q", test.switchOn, i, backend.Name(), test.want[i])
			}
		}
	}
}

// TestRunRejectsMissingConfigBeforeBuildingAdapters 验证缺失配置在构建适配器前失败。
func TestRunRejectsMissingConfigBeforeBuildingAdapters(t *testing.T) {
	var stderr bytes.Buffer
	code := run(context.Background(), nil, t.TempDir()+"/absent.ini", &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "load configuration") {
		t.Fatalf("unexpected error output: %s", stderr.String())
	}
}

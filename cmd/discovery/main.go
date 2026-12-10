// 文件功能：加载运行配置并组装 Discovery 命令行应用依赖。
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"discovery/internal/adapters/backend/n9e"
	"discovery/internal/adapters/backend/telegraf"
	"discovery/internal/adapters/discovery/linux"
	"discovery/internal/adapters/history/jsonstore"
	"discovery/internal/adapters/notify"
	"discovery/internal/adapters/reporter"
	"discovery/internal/app"
	"discovery/internal/app/ports"
	"discovery/internal/config"
	"discovery/internal/platform/httpclient"
	linuxplatform "discovery/internal/platform/linux"
	"discovery/internal/platform/logger"
)

const defaultConfigPath = "/etc/discovery.ini"

// main 将应用执行结果转换为进程退出状态。命令形式见 Documents/SDD/design.md。
// 完整示例：./<discovery-binary> [--debug] [query|update|update_force|delete]。
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], defaultConfigPath, os.Stderr)
	stop()
	os.Exit(code)
}

// run 解析命令、验证配置、组装依赖并执行单条用例。支持 query、update、update_force、delete，
// 可附加 --debug；未指定命令时默认 query。完整命令示例见 Documents/SDD/design.md。
func run(ctx context.Context, args []string, configPath string, stderr io.Writer) int {
	options, err := app.ParseArgs(args)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	log := logger.New()
	if options.Debug {
		log.SetDebug(true)
	}
	notifier := notify.FeishuNotifier{HostIP: cfg.App.IP}
	if strings.HasPrefix(cfg.App.Feishu, "http://") || strings.HasPrefix(cfg.App.Feishu, "https://") {
		notifier.Endpoint = cfg.App.Feishu
	} else {
		notifier.WebhookToken = cfg.App.Feishu
	}
	reporting := reporter.CombinedReporter{Logger: log, InfoLog: log, Notifier: notifier}
	client := httpclient.Client{HTTP: &http.Client{Timeout: 5 * time.Second}}
	manager := linuxplatform.SystemdManager{}
	runner := app.Runner{
		Discoverer: linux.Collector{Config: cfg},
		History:    jsonstore.Store{Path: cfg.App.PidServiceHisFile},
		Exporter:   linux.KafkaExporter{IP: cfg.App.IP},
		Reporter:   reporting,
		Backends:   buildBackends(cfg, client, manager),
	}
	if err := runner.Run(ctx, options.Command); err != nil {
		log.Error(err.Error())
		return 1
	}
	return 0
}

// buildBackends 按 SwitchOn 构建后端列表，并固定 both 的执行顺序。
func buildBackends(cfg config.Config, client httpclient.Client, manager linuxplatform.ServiceManager) []ports.Backend {
	switch strings.ToLower(strings.TrimSpace(cfg.App.SwitchOn)) {
	case "n9e":
		return []ports.Backend{n9e.New(cfg, client, manager)}
	case "prom":
		return []ports.Backend{telegraf.New(cfg, client, manager)}
	case "both":
		return []ports.Backend{n9e.New(cfg, client, manager), telegraf.New(cfg, client, manager)}
	default:
		return nil
	}
}

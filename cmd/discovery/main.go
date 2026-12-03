// 文件功能：加载运行配置并组装 Discovery 命令行应用依赖。
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"discovery/internal/app"
	"discovery/internal/backend"
	"discovery/internal/backend/n9e"
	"discovery/internal/backend/telegraf"
	"discovery/internal/config"
	"discovery/internal/discovery/linux"
	"discovery/internal/history/jsonstore"
	"discovery/internal/logging"
	"discovery/internal/notify"
	"discovery/internal/platform/httpclient"
	linuxplatform "discovery/internal/platform/linux"
)

const defaultConfigPath = "/etc/discovery.ini"

// main 将应用执行结果转换为进程退出状态。
func main() { os.Exit(run(os.Args[1:], defaultConfigPath, os.Stderr)) }

// run 解析命令、验证配置、组装依赖并执行单条用例。
func run(args []string, configPath string, stderr io.Writer) int {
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
	logger := logging.New()
	if options.Debug {
		logger.SetDebug(true)
	}
	notifier := notify.FeishuNotifier{HostIP: cfg.App.IP}
	if strings.HasPrefix(cfg.App.Feishu, "http://") || strings.HasPrefix(cfg.App.Feishu, "https://") {
		notifier.Endpoint = cfg.App.Feishu
	} else {
		notifier.WebhookToken = cfg.App.Feishu
	}
	reporter := app.CombinedReporter{Logger: logger, InfoLog: logger, Notifier: notifier}
	client := httpclient.Client{HTTP: &http.Client{Timeout: 5 * time.Second}}
	manager := linuxplatform.SystemdManager{}
	runner := app.Runner{
		Discoverer: linux.Collector{Config: cfg},
		History:    jsonstore.Store{Path: cfg.App.PidServiceHisFile},
		Exporter:   linux.KafkaExporter{IP: cfg.App.IP},
		Reporter:   reporter,
		Backends:   buildBackends(cfg, client, manager),
	}
	if err := runner.Run(options.Command); err != nil {
		logger.Error(err.Error())
		return 1
	}
	return 0
}

// buildBackends 按 SwitchOn 构建后端列表，并固定 both 的执行顺序。
func buildBackends(cfg config.Config, client httpclient.Client, manager linuxplatform.ServiceManager) []backend.Backend {
	switch strings.ToLower(strings.TrimSpace(cfg.App.SwitchOn)) {
	case "n9e":
		return []backend.Backend{n9e.New(cfg, client, manager)}
	case "prom":
		return []backend.Backend{telegraf.New(cfg, client, manager)}
	case "both":
		return []backend.Backend{n9e.New(cfg, client, manager), telegraf.New(cfg, client, manager)}
	default:
		return nil
	}
}


package main

import (
	"discovery/app"
	"discovery/env"
	"discovery/pkg"
	"discovery/pkg/setting"
	"fmt"
	"github.com/alecthomas/kingpin/v2"
	"github.com/sirupsen/logrus"
	//prefixed "github.com/x-cray/logrus-prefixed-formatter"
	"os"
)


//var stdFormatter *prefixed.TextFormatter  // 命令行输出格式
//var fileFormatter *prefixed.TextFormatter // 文件输出格式
//
//func init() {
//
//	stdFormatter = &prefixed.TextFormatter{
//		FullTimestamp:   true,
//		TimestampFormat: "2006-01-02.15:04:05.000000",
//		ForceFormatting: true,
//		ForceColors:     true,
//		DisableColors:   false,
//	}
//	fileFormatter = &prefixed.TextFormatter{
//		FullTimestamp:   true,
//		TimestampFormat: "2006-01-02.15:04:05.000000",
//		ForceFormatting: true,
//		ForceColors:     false,
//		DisableColors:   true,
//	}
//	logrus.SetFormatter(stdFormatter)
//
//}

func main() {


	setting.Setup()
	//bool类型参数，可以通过 --debug使该值为true
	debug        := kingpin.Flag("debug", "Enable debug mode.").Bool()
	cmd_type     := kingpin.Arg("cmd_type", "query|update|update_force|delete").Default("query").String()

	kingpin.Parse()

	// 对指针进行取值操作
	if *debug {
		logrus.SetLevel(logrus.TraceLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}

	//logPath, _ := os.Getwd() // 后期可以配置
	//logName := fmt.Sprintf("%s/access_log.", logPath)
	//writer, _ := rotatelogs.New(logName + "%Y%m%d")
	//lfHook := lfshook.NewHook(lfshook.WriterMap{
	//	logrus.InfoLevel:  writer,
	//	logrus.DebugLevel: writer,
	//	logrus.ErrorLevel: writer,
	//}, fileFormatter)
	//logrus.AddHook(lfHook)
	//logrus.SetOutput(os.Stdout)

	fmt.Println("***************env and ip*********************")
	fmt.Println(fmt.Sprintf("env: %s \nip: %s", setting.AppSetting.ENV, setting.AppSetting.IP))

	n9eConfig, err := env.SetEnv(setting.AppSetting.ENV, setting.AppSetting.IP, *cmd_type)
	if err != nil {
		logrus.Error(err.Error())
		os.Exit(1)
	}

	err = app.Run(n9eConfig)
	if err != nil {
		logrus.Error("main:", err.Error())
		err = pkg.SendMsg(err.Error())
		if err != nil {
			logrus.Error(err.Error())
			os.Exit(1)
		}
		os.Exit(1)
	}

}
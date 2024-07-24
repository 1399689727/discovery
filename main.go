
package main

import (
	"discovery/app"
	"discovery/pkg/logger"
	"discovery/pkg/message"
	"discovery/pkg/setting"
	"fmt"
	"github.com/alecthomas/kingpin/v2"
	"github.com/sirupsen/logrus"
	"os"
)


func main() {


	setting.Setup()
	//bool类型参数，可以通过 --debug使该值为true
	debug        := kingpin.Flag("debug", "Enable debug mode.").Bool()
	cmd_type     := kingpin.Arg("cmd_type", "query|update|update_force|delete").Default("query").String()

	kingpin.Parse()

	// 对指针进行取值操作
	if *debug {
		logger.Log.SetLevel(logrus.DebugLevel)
	} else {
		logger.Log.SetLevel(logrus.InfoLevel)
	}

	fmt.Println(fmt.Sprintf("ip: %s", setting.AppSetting.IP))

	err := app.Run(*cmd_type)
	if err != nil {
		logger.Error(err.Error())
		err = message.Feishu("main error")
		if err != nil {
			logger.Error(err.Error())
			os.Exit(1)
		}
		os.Exit(1)
	}
	logger.Info("finish")

}
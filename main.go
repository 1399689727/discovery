
package main

import (
	"discovery/app"
	"discovery/pkg"
	"discovery/pkg/setting"
	"fmt"
	"github.com/alecthomas/kingpin/v2"
	"github.com/sirupsen/logrus"
	//prefixed "github.com/x-cray/logrus-prefixed-formatter"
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
		logrus.SetLevel(logrus.TraceLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}

	fmt.Println(fmt.Sprintf("ip: %s", setting.AppSetting.IP))

	err := app.Run(*cmd_type)
	if err != nil {
		logrus.Error(err.Error())
		err = pkg.SendMsg(err.Error())
		if err != nil {
			logrus.Error(err.Error())
			os.Exit(1)
		}
		os.Exit(1)
	}

}
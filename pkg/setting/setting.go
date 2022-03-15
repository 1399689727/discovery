package setting

import (
	"log"
	"github.com/go-ini/ini"
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/util"
)

type App struct {

	Netstat 		string
	RuntimeRootPath string
	LogSavePath 	string
	LogSaveName 	string
	LogFileExt  	string
	TimeFormat  	string
	IP	        	string
	ENV         	string
	JAVA	    	string
	AGENT    		string
	FREQUENCE		int
}

var AppSetting = &App{}


type GZ struct {
	URL      string
	TOKEN    string
	Nodes    string
	DBID	 string
	PATH	 string
}

var GzSetting = &GZ{}


type US struct {

	URL       string
	TOKEN     string
	Nodes     string
	DBID	  string
	PATH	  string
}

var UsSetting = &US{}


var cfg *ini.File


// mapTo map section
func mapTo(section string, v interface{}) {
	err := cfg.Section(section).MapTo(v)
	if err != nil {
		log.Fatalf("Cfg.MapTo %s err: %v", section, err)
	}
}




func Setup() {

	var err error
	fmt.Println(util.GetCurrentAbPath())
	cfg, err = ini.Load(fmt.Sprintf("%s/conf/app.ini", util.GetCurrentAbPath()))
	if err != nil {
		log.Fatalf("setting.Setup, fail to parse 'conf/app.ini': %v", err)
	}
	mapTo("app", AppSetting)
	mapTo("gz", GzSetting)
	mapTo("us", UsSetting)

}
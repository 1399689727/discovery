package setting

import (
	"github.com/go-ini/ini"
	"log"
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
	JavaNetstat     string
	JAVA	    	string
	AGENT    		string
	FREQUENCE		int
	Feishu          string
	ManualNodes     string
}

var AppSetting = &App{}


type GZ struct {
	URL      string
	TOKEN    string
	Nodes    string
	DBID	 string
	PATH	 string
	User 	string
	Pwd     string
	ConnString  string
	Port  	int
	DB    	string
}

var GzSetting = &GZ{}


type US struct {

	URL       string
	TOKEN     string
	Nodes     string
	DBID	  string
	PATH	  string
	User 	  string
	Pwd       string
	ConnString  string
	Port  	  int
	DB    	  string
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
	cfg, err = ini.Load("/etc/discovery.ini")
	if err != nil {
		log.Fatalf("setting.Setup, fail to parse 'conf/app.ini': %v", err)
	}
	mapTo("app", AppSetting)
	mapTo("gz", GzSetting)
	mapTo("us", UsSetting)

}
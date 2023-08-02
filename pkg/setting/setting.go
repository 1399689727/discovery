package setting

import (
	"github.com/go-ini/ini"
	"log"
)

type App struct {

	Netstat 		string
	//RuntimeRootPath string
	//LogSavePath 	string
	//LogSaveName 	string
	//LogFileExt  	string
	TimeFormat  	string
	IP	        	string
	ENV         	string
	JavaNetstat     string
	JAVAFeature	    string
	AGENT    		string
	FREQUENCE		int
	Feishu                string
	ManualN9eBranches     string
	MyUserPwd       	  string
	MgoUserPwd      	  string
	RabbitUserPwd         string
	TelegrafConf		  string
}

var AppSetting = &App{}


type Config struct {
	URL            string
	TOKEN    	   string
	N9eBranches    string
	DBID	       string
	PATH	       string
	User 	       string
	Pwd            string
	ConnString     string
	Port  	       int
	DB    	       string
}

var GzSetting = &Config{}
var UsSetting = &Config{}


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
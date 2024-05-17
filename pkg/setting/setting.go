package setting

import (
	"github.com/go-ini/ini"
	"log"
)

type App struct {

	Netstat 		string
	JavaNetstat     string
	JAVAFeature	    string
	//RuntimeRootPath string
	//LogSavePath 	  string
	//LogSaveName 	  string
	//LogFileExt  	  string
	Feishu          string
	TimeFormat  	string
	IP	        	string
	//ENV         	string
	SwitchOn		string

	DBAURL			string
	DBATOKEN		string

	User				string
	Pwd					string
	ConnString			string
	Port				int
	DB					string
}

type N9e struct {

	N9eURL            	string
	N9eTOKEN    	    string
	N9eAGENT    		string
	N9eFREQUENCE		int
	N9eManualBranches   string
	N9eBranches    		string
	N9eDBID	       		string
	N9ePATH	       		string
}

type Pro struct {

	MyUserPwd       	string
	MgoUserPwd      	string
	RabbitUserPwd   	string
	PromeTelegrafConf	string
}

var AppSetting = &App{}
var N9eSetting = &N9e{}
var ProSetting = &Pro{}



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
	cfg, err = ini.Load("/etc/discovery_test.ini")
	if err != nil {
		log.Fatalf("setting.Setup, fail to parse '/etc/discovery_test.ini': %v", err)
	}
	mapTo("app", AppSetting)
	mapTo("n9e", N9eSetting)
	mapTo("pro", ProSetting)
}
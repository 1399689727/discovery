package setting

import (
	"log"
	"github.com/go-ini/ini"
	"os/exec"
	"path/filepath"
	"strings"
	"fmt"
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

	file, _ := exec.LookPath(os.Args[0])
	path, _ := filepath.Abs(file)
	index := strings.LastIndex(path, string(os.PathSeparator))
	path = path[:index]
	fmt.Println("path:", path)
	cfg, err = ini.Load("conf/app.ini")
	if err != nil {
		log.Fatalf("setting.Setup, fail to parse 'conf/app.ini': %v", err)
	}
	mapTo("app", AppSetting)
	mapTo("gz", GzSetting)
	mapTo("us", UsSetting)

}
package my

import (
	"database/sql"
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"strings"
)

type My struct {
	ConnStr string
}

func (my *My)SetEnv(env string, ip string) error {

	var ConnStr string
	if env == "gz" {

		ConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.GzSetting.User, setting.GzSetting.Pwd, setting.GzSetting.ConnString, setting.GzSetting.Port, setting.GzSetting.DB)
	}  else if env == "us" {
		ConnStr = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", setting.UsSetting.User, setting.UsSetting.Pwd, setting.UsSetting.ConnString, setting.UsSetting.Port, setting.UsSetting.DB)
	}
	my.ConnStr = ConnStr
	return nil
}

func (my *My)Write(instance_map map[int]string) error {

	db, err := sql.Open("mysql", my.ConnStr)
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		panic(err.Error())
	}
	sql := fmt.Sprintf("delete from ip_instance_mapping where host='%s'", setting.AppSetting.IP)
	res, err := db.Exec(sql)
	if err != nil {
		fmt.Println(err)
		return err
	}
	row, err := res.RowsAffected()
	if err != nil {
		fmt.Println(err)
		return err
	}
	fmt.Println("delete rows:", row)

	for pid, service_port := range instance_map {
		service := strings.Split(service_port, ".")[0]
		port := strings.Split(service_port, ".")[1]
		fmt.Println(pid)
		fmt.Println(service)
		fmt.Println(port)
	}
	return nil
}
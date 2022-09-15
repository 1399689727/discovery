package n9e

import (
	"database/sql"
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"strings"
)

func (n9e *N9e)Write(instance_map map[int]string) error {

	db, err := sql.Open("mysql", n9e.MyConnStr)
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
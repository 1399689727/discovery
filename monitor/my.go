package monitor

import (
	"database/sql"
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	_ "github.com/go-sql-driver/mysql"
	"strconv"
	"strings"
)


func (n9e *N9e)UpdateDB() error {

	//fmt.Println("n9e.MyConnStr:", n9e.MyConnStr)
	db, err := sql.Open("mysql", n9e.MyConnStr)
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		panic(err.Error())
	}
	// delete this server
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

	// update this server
	var val_list []string
	for pid, service_port := range n9e.InstanceMap {
		service := strings.Split(service_port, ":::")[0]
		port, _ := strconv.Atoi(strings.Split(service_port, ":::")[1])
		val_list = append(val_list, fmt.Sprintf("('%s', %d,'%s',%d)",setting.AppSetting.IP, pid, service, port))

	}
	values := strings.Join(val_list, ",")
	if len(val_list) == 0 {
		logging.Info("len(val_list) = 0")
		return nil
	}
	//fmt.Println(values)
	insert_sql := fmt.Sprintf("insert into ip_instance_mapping(host, pid, service, port) values %s", values)
	fmt.Println(insert_sql)
	res, err = db.Exec(insert_sql)
	if err != nil {
		fmt.Println(err)
		return err
	}
	row, err = res.RowsAffected()
	if err != nil {
		fmt.Println(err)
		return err
	}
	fmt.Println("update rows:", row)
	return nil
}
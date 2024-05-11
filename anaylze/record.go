package anaylze

import (
	"database/sql"
	"discovery/env"
	"discovery/pkg/setting"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/sirupsen/logrus"
	"strconv"
	"strings"
)


type Record struct {
	Config 					 *env.N9eConfig
	MyConnStr 		  		string
	PidServicePortMap       map[string][]int    // 入参： pid service = port list
	NewPidServicePortMap    map[string][]int
}

type IPService struct {
	SERVICE string
	PID     int
	Ports    string
}

// 接口 Netstat：    netstat实时获取的端口列表, 增量记录 /tmp/netstat.log
// 接口 JavaNetstat：JavaNetstat实时获取的端口列表, 增量记录 /tmp/javanetstat.log
// 本地记录到log文件，需要增量更新。

func (r *Record)Run() error {

	db, err := sql.Open("mysql", r.MyConnStr)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	if r.Config.CmdType == "query" {

		return nil
	}

	if r.Config.CmdType == "delete" || r.Config.CmdType == "update_force" {

		// delete this server
		sql := fmt.Sprintf("delete from ip_instance_mapping where host='%s'", setting.AppSetting.IP)
		fmt.Println(sql)
		res, err := db.Exec(sql)
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
		row, err := res.RowsAffected()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
		fmt.Println("delete rows:", row)
	}

	if r.Config.CmdType == "update"  || r.Config.CmdType == "update_force" {

		// update this server
		var val_list []string
		for pid_service, ports := range r.PidServicePortMap {
			//fmt.Println(strings.Split(pid_service, ":::")[0])
			_pid, err := strconv.Atoi(strings.Split(pid_service, ":::")[0])
			if err != nil {
				logrus.Error(err.Error())
				return err
			}
			service := strings.Split(pid_service, ":::")[1]
			for _, port := range ports {
				// 172.30.65.37', %!d(string=haproxy),'22165',3306
				val_list = append(val_list, fmt.Sprintf("('%s', %d,'%s',%d)",setting.AppSetting.IP, _pid, service, port))
			}
		}
		values := strings.Join(val_list, ",")
		if len(val_list) == 0 {
			logrus.Debug("len(val_list) = 0")
			return nil
		}

		//  fmt.Println(values)
		// insert into ip_instance_mapping(`HOST`,PID,SERVICE,`PORT`) values("172.31.222.183", 1741, "haproxy", 1080) on DUPLICATE KEY update update_time=CURRENT_TIMESTAMP();
		insert_sql := fmt.Sprintf("insert into ip_instance_mapping(`HOST`,PID,SERVICE,`PORT`) values %s on DUPLICATE KEY update update_time=CURRENT_TIMESTAMP()", values)
		fmt.Println(insert_sql)
		res, err := db.Exec(insert_sql)
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
		row, err := res.RowsAffected()
		if err != nil {
			logrus.Error(err.Error())
			return err
		}
		logrus.Debug("update rows:", row)
	}

	query_sql := fmt.Sprintf("select service, pid, group_concat(port order by port) as ports from ip_instance_mapping where host='%s' group by service, pid", setting.AppSetting.IP)

	NewPidServicePortMap := map[string][]int{}
	rows, err := db.Query(query_sql)
	if err != nil {
		return err
	}
	defer  rows.Close()

	for rows.Next() {
		var ip IPService
		err = rows.Scan(&ip.SERVICE, &ip.PID, &ip.Ports)
		if err != nil {
			return err
		}
		Ports := []int{}
		for _, port := range strings.Split(ip.Ports, ",") {
			int_port, err := strconv.Atoi(port)
			if err != nil {
				return err
			}
			Ports = append(Ports, int_port)
		}
		//key := fmt.Sprintf("%s:::%s", strconv.Itoa(pid), service)
		NewPidServicePortMap[fmt.Sprintf("%s:::%s", strconv.Itoa(ip.PID), ip.SERVICE)] = Ports
	}
	r.NewPidServicePortMap = NewPidServicePortMap
	logrus.Info("NewPidServicePortMap:", r.NewPidServicePortMap)
	return nil
}


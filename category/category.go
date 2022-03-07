package category

import (
	"os/exec"
	"strings"
	"strconv"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
)


type Category struct {

	Template    map[string]int	 // service port
	Current     map[int]string	 // port    service
	UpdateBranches []int

}


func (category *Category)Write(force int) error {

	// 需求1：组装端口告警
	if force == 1 {
		// 删除目录下的所有文件
	}

	// 生成新的文件

	return nil
}


func (category *Category)SetBranchs() error {

	// 需求2：生成需要插入的n9e branch的记录
	var branch int
	current_db_map := make(map[string]int)

	// 去重
	for _, db := range category.Current {
		current_db_map[db] = 0
	}

	// 生成待更新的分支
	for db, _ := range current_db_map {
		branch = category.Template[db]
		if branch > 0 {
			logging.Info("branch:", branch)
			category.UpdateBranches = append(category.UpdateBranches, branch)
		}
	}
	logging.Info("UpdateBranches:", category.UpdateBranches)
	return nil

}



func  (category *Category)GetServices() error {




	var out_byte []byte
	var err error
	var cmd *exec.Cmd
	var out_str, db string
	var out_slice, db_slice []string
	var port int
	current_map := make(map[int]string)

	// n9e_url = "https://n9e-cn.tigerbrokers.net/api/rdb/node/2323/resources/bind"
	// fmt.Println(setting.AppSetting.Netstat)
	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.Netstat)

	//cmd = exec.Command("/bin/sh", "-c", `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|2181|11111"|grep -v "127.0.0.1"|awk '{print $7,$4}'`)
	if out_byte, err = cmd.Output(); err != nil {
		logging.Error(err)
		return err
	}
	out_str = string(out_byte)
	out_slice = strings.Split(out_str, "\n")

	logging.Info(out_slice)
	for _, value := range out_slice {

		if len(value) > 0 {
			db_slice = strings.Split(value, " ")

			port_slice := strings.Split(db_slice[1], ":")
			logging.Info(len(port_slice))
			port, _ = strconv.Atoi(port_slice[len(port_slice)-1])

			db = strings.Split(db_slice[0], "/")[1]
			logging.Info("port:", port, "db:", db)
			current_map[port] = db
		}
	}
	category.Current = current_map
	logging.Info(category.Current)
	return nil

}
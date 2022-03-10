package category

import (
	"os/exec"
	"strings"
	"strconv"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
)


type Category struct {

	Template    		    map[string]int	     // service port
	JAVATemplate            map[int]string
	DistinctCurrentService  map[string]int
	CurrentService     		map[int][]string	 // port    service
	UpdateBranches 		    []int

}


func (category *Category)Write(force int) error {

	// 需求1：组装端口告警
	if force == 1 {
		// 删除目录下的所有文件
	}

	// 生成新的文件

	//cmd := exec.Command("/bin/sh", "-c", setting.AppSetting.Netstat)

	return nil
}

func (category *Category)JAVA() error {

	java_map := make(map[int]string)
	for _, val  := range strings.Split(setting.AppSetting.JAVA, "|") {

		// JAVA = 2181:zookeeper|9092:kafka|11111:canal
		service_slice := strings.Split(val, ":")
		port, _ := strconv.Atoi(service_slice[0])
		java_map[port] = service_slice[1]
	}

	category.JAVATemplate = java_map

	logging.Info("category.JAVATemplate:", category.JAVATemplate)

	return nil
}

func (category *Category)SetN9eBranches() error {

	// 需求2：生成需要插入的n9e branch的记录
	var branch int
	//current_db_map := make(map[string]int)
	//
	//// 按照数据库类型去重
	//for _, db := range category.CurrentService {
	//	current_db_map[db] = 0
	//}
	logging.Info("category.DistinctCurrentService:", category.DistinctCurrentService)
	// 生成待更新的分支
	for db, _ := range category.DistinctCurrentService {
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
	var out_str, service string
	var out_slice, row_slice []string
	var port int
	distinct_current_map := make(map[string]int)
	current_map := make(map[int][]string)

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

			row_slice = strings.Split(value, " ")
			
			port_slice := strings.Split(row_slice[1], ":")
			port, _ = strconv.Atoi(port_slice[len(port_slice)-1])
			
			service = strings.Split(row_slice[0], "/")[1]
			pid_str := strings.Split(row_slice[0], "/")[0]
			//pid, _ = strconv.Atoi(strings.Split(row_slice[0], "/")[0])
			logging.Info("port:", port, "service:", service, "pid:", pid_str)

			current_map[port] = []string{pid_str, service}
			distinct_current_map[service] = 0
		}
	}
	category.DistinctCurrentService = distinct_current_map
	category.CurrentService = current_map
	logging.Info(category.CurrentService)
	return nil

}
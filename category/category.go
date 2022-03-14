package category

import (
	"os/exec"
	"strings"
	"strconv"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"fmt"
)


type Category struct {

	Template    		    map[string]int	     // service port
	JAVATemplate            map[int]string       //  2181:zookeeper|9092:kafka|11111:canal
	N9eMap  			    map[string]int
	ServerMap     		    map[int]string	 // port    service
	UpdateBranches 		    []int

}




func (category *Category)SetServer(force int) error {

	var cmd *exec.Cmd
	var out_byte []byte
	var err error

	if force == 1 {

		// delete folder
		force_cmd := fmt.Sprintf("/bin/rm -f %s/*", setting.AppSetting.AGENT)
		logging.Info("command_str: ", force_cmd)
		fmt.Println("command_str: ", force_cmd)
		cmd = exec.Command("/bin/sh", "-c", force_cmd)
		//cmd = exec.Command("/bin/sh", "-c", `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|2181|11111"|grep -v "127.0.0.1"|awk '{print $7,$4}'`)
		if out_byte, err = cmd.Output(); err != nil {
			logging.Error(err)
			return err
		}
		logging.Info("string(out_byte):", string(out_byte))

	}

	// add folder
	add_cmd := fmt.Sprintf("/bin/mkdir -p %s", setting.AppSetting.AGENT)
	logging.Info("command_str: ", add_cmd)
	cmd = exec.Command("/bin/sh", "-c", add_cmd)
	//cmd = exec.Command("/bin/sh", "-c", `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|2181|11111"|grep -v "127.0.0.1"|awk '{print $7,$4}'`)
	if out_byte, err = cmd.Output(); err != nil {
		logging.Error(err)
		return err
	}
	logging.Info("string(out_byte):", string(out_byte))

	fmt.Println("**********************************************************")
	for port, service := range category.ServerMap {
		command_str := fmt.Sprintf("/bin/echo '%s' > %s/%d_%d", service, setting.AppSetting.AGENT, setting.AppSetting.FREQUENCE, port)
		logging.Info("command_str: ", command_str)
		fmt.Println("command_str: ", command_str)
		cmd = exec.Command("/bin/sh", "-c", command_str)
		//cmd = exec.Command("/bin/sh", "-c", `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|2181|11111"|grep -v "127.0.0.1"|awk '{print $7,$4}'`)
		if out_byte, err = cmd.Output(); err != nil {
			logging.Error(err)
			return err
		}
		logging.Info("string(out_byte):", string(out_byte))
	}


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

func (category *Category)SetN9e() error {

	// 生成需要插入的n9e branch的记录
	var branch int

	logging.Info("category.N9eMap:", category.N9eMap)
	// 生成待更新的分支
	for service, _ := range category.N9eMap {

		branch = category.Template[service]
		if branch > 0 {
			logging.Info("branch:", branch)
			category.UpdateBranches = append(category.UpdateBranches, branch)
		}
	}
	logging.Info("UpdateBranches:", category.UpdateBranches)
	return nil

}



func  (category *Category)GetServices() error {


	var out_byte, out_byte_proc []byte
	var err error
	var cmd, cmd_proc *exec.Cmd
	n9e_map := make(map[string]int)
	server_map := make(map[int]string)

	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.Netstat)
	//cmd = exec.Command("/bin/sh", "-c", `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|2181|11111"|grep -v "127.0.0.1"|awk '{print $7,$4}'`)
	if out_byte, err = cmd.Output(); err != nil {
		logging.Error(err)
		return err
	}
	out_slice := strings.Split(string(out_byte), "\n")

	logging.Info("out_slice: ", out_slice)
	
	for _, value := range out_slice {

		if len(value) > 0 {

			row_slice := strings.Split(value, " ")
			
			port_slice := strings.Split(row_slice[1], ":")
			port, _ := strconv.Atoi(port_slice[len(port_slice)-1])
			pid, _ := strconv.Atoi(strings.Split(row_slice[0], "/")[0])

			proc := fmt.Sprintf("cat /proc/%d/status|grep Name|awk '{print $NF}'", pid)
			logging.Info("proc: ", proc)
			cmd_proc = exec.Command("/bin/sh", "-c", proc)

			if out_byte_proc, err = cmd_proc.Output(); err != nil {
				logging.Error(err)
				return err
			}
			service := string(out_byte_proc)
			logging.Info("service: ", service)
			if service == "java" {
				service = category.JAVATemplate[port]
			}
			service = strings.TrimSpace(service)
			
			logging.Info("port:", port, "service:", service, "pid:", pid)

			server_map[port] = service
			// n9e_map 去重
			n9e_map[service] = 0
		}
	}
	category.N9eMap = n9e_map
	category.ServerMap = server_map
	logging.Info("category.N9eMap: ", category.N9eMap, " category.ServerMap: ", category.ServerMap)
	return nil

}
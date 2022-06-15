package category

import (
	"os/exec"
	"strings"
	"strconv"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/n9e"
	"fmt"
)


type Category struct {

	Template    		    map[string]int	     // service port
	JAVATemplate            map[string]string    //  2181:zookeeper|9092:kafka|11111:canal
	                                             // zookeeper:apache-zookeeper|canal:/usr/local/canal|otter:otter_node
	N9eMap  			    map[string]int
	ServerMap     		    map[int]string	 // port    service

}


func (category *Category)JAVA() error {

	java_map := make(map[string]string)
	for _, val  := range strings.Split(setting.AppSetting.JAVA, "|") {

		// JAVA = 2181:zookeeper|9092:kafka|11111:canal
		service_slice := strings.Split(val, ":")
// 		port, _ := strconv.Atoi(service_slice[0])
		java_map[service_slice[0]] = service_slice[1]
	}

	category.JAVATemplate = java_map

	logging.Info("category.JAVATemplate:", category.JAVATemplate)

	return nil
}

func (category *Category)getJavaServices() error {

	var ps_raw_result, ps_byte_result []byte
	var err error
	var cmd, cmd_proc *exec.Cmd
	n9e_map := make(map[string]int)
	server_map := make(map[int]string)

	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.JavaNetstat)
	if ps_raw_result, err = cmd.Output(); err != nil {
		logging.Error(err)
		return err
	}
	out_slice := strings.Split(string(ps_raw_result), "\n")

	logging.Info("out_slice: ", out_slice)

	for _, value := range out_slice {

		if len(value) > 0 {

			row_slice := strings.Split(value, " ")
			fmt.Println("row_slice:", row_slice)
			port_slice := strings.Split(row_slice[1], ":")
			port, _ := strconv.Atoi(port_slice[len(port_slice)-1])
			pid, _ := strconv.Atoi(strings.Split(row_slice[0], "/")[0])
            fmt.Println("pid:", pid, " port:", port)
			ps_cmd := fmt.Sprintf("ps -ef|grep -v grep|grep %d'", pid)
			fmt.Println("ps_cmd:", ps_cmd)
			logging.Info("ps_cmd: ", ps_cmd)
			ps_raw_result = exec.Command("/bin/sh", "-c", ps_cmd)

			if ps_byte_result, err = ps_raw_result.Output(); err != nil {
				logging.Error(err)
				return err
			}
			ps_str_result := strings.TrimSpace(string(ps_byte_result))
			for service_tag, service := range category.JAVATemplate{

			    if strings.Contains(ps_str_result, service_tag) {
                    server_map[port] = service
                    // n9e_map 去重
                    n9e_map[service] = 0
                    fmt.Println("port:", port, "java_service:", service, "pid:", pid)
                    logging.Info("port:", port, "java_service:", service, "pid:", pid)

			    }

			}
		}
	}
	category.N9eMap = n9e_map
	category.ServerMap = server_map
	logging.Info("category.N9eMap: ", category.N9eMap, " category.ServerMap: ", category.ServerMap)
	return nil

}


func  (category *Category)getServices() error {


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
			service := strings.TrimSpace(string(out_byte_proc))

// 			if service == "java" {
//
//              identify_service := fmt.Sprintf("ps -ef|grep -v grep|grep %d", pid)
// 			    cmd_java = exec.Command("/bin/sh", "-c", identify_service)
// 				service = category.JAVATemplate[port]
// 			}
			fmt.Println("port:", port, "service:", service, "pid:", pid)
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


func (category Category) SetServer(n9e *n9e.N9e, CmdType int) error {


	// 同步监控列表
	category.Template = n9e.Template
	// 更新监控的JAVA列表
	category.JAVA()

    // 生成java需要维护的服务；
    err := category.getJavaServices()
    if err != nil {
        logging.Error(err.Error())
    }

	// 生成需要维护的服务：维护自动端口监控、维护N9E的数据库分支
	err = category.getServices()
	if err != nil {
		logging.Error(err.Error())
	}
	// 生成自动端口监控
	category.setServer(CmdType)
	// 生成N9E待更新的分支
	category.setN9e(n9e)

	return nil

}
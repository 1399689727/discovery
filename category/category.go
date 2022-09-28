package category

import (
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"os/exec"
	"strconv"
	"strings"
)


type Category struct {

	Template    		    map[string]int	     // service port
	ManualTemplate    		map[string]int
	JAVATemplate            map[string]string    //  2181:zookeeper|9092:kafka|11111:canal
                                 // zookeeper:apache-zookeeper|canal:/usr/local/canal|otter:otter_node
	N9eMap  			    map[string]int
	//ServerMap     		    map[int]string	 // port    service
	InstanceMap				map[int]string	 // pid    service_port
	UpdateNodes       		map[int]int

}


func (category *Category)JAVA() error {

	java_map := make(map[string]string)
	for _, val  := range strings.Split(setting.AppSetting.JAVA, "|") {

		service_slice := strings.Split(val, ":")
		java_map[service_slice[0]] = service_slice[1]
	}

	category.JAVATemplate = java_map

	logging.Info("category.JAVATemplate:", category.JAVATemplate)

	return nil
}

func MergeMap(mObj ...map[string]int) map[string]int {
    newObj := map[string]int{}
    for _, m := range mObj {
        for k, v := range m {
            newObj[k] = v
        }
    }
    return newObj
}

func MergeMapInt(mObj ...map[int]string) map[int]string {
    newObj := map[int]string{}
    for _, m := range mObj {
        for k, v := range m {
            newObj[k] = v
        }
    }
    return newObj
}

func isMatch(pid int, service_tag string) (bool, error) {

	var ps_byte_result []byte
	var err error

	ps_cmd := fmt.Sprintf("ps -ef|grep -v grep|grep %d", pid)
	logging.Info("ps_cmd: ", ps_cmd)
	ps_raw_result := exec.Command("/bin/sh", "-c", ps_cmd)

	if ps_byte_result, err = ps_raw_result.Output(); err != nil {
		logging.Error(err)
		return false, err
	}
	ps_str_result := strings.TrimSpace(string(ps_byte_result))
	logging.Info(fmt.Sprintf("ps_str_result: %s service_tag: %s",ps_str_result, service_tag))
	if strings.Contains(ps_str_result, service_tag) {
		logging.Info("yes")
		return true, nil
	} else {
		logging.Info("no")
		return false, nil
	}
}

func (category *Category)getJavaServices() error {
	// 1，先通过netstat监控java服务；
	// 2，java服务看不到service name，所以特征是从ps -ef去匹配配置文件JAVA中的特征判断那些java服务是需要被关注的，已经如果注册到n9e
	var ps_byte_result []byte
	var err error
	var cmd *exec.Cmd
	n9e_map := make(map[string]int)
	pid_map := make(map[int]int)
	instance_map := make(map[int]string)

	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.JavaNetstat)
	if ps_byte_result, err = cmd.Output(); err != nil {
		logging.Error(err)
		return err
	}
	out_slice := strings.Split(string(ps_byte_result), "\n")

	logging.Info("out_slice: ", out_slice)

	for _, value := range out_slice {

		if len(value) > 0 {

		   row_slice := strings.Split(value, " ")
		   port, _ := strconv.Atoi(row_slice[1])
		   pid, _ := strconv.Atoi(strings.Split(row_slice[0], "/")[0])

		   // 获取最小的port
           if _, ok := pid_map[pid]; !ok {
              pid_map[pid] = port
           }
        }
    }

    for pid, port := range pid_map {

        //ps_cmd := fmt.Sprintf("ps -ef|grep -v grep|grep %d", pid)
        //logging.Info("ps_cmd: ", ps_cmd)
        //ps_raw_result = exec.Command("/bin/sh", "-c", ps_cmd)
		//
        //if ps_byte_result, err = ps_raw_result.Output(); err != nil {
        //    logging.Error(err)
        //    return err
        //}
        //ps_str_result := strings.TrimSpace(string(ps_byte_result))

        for service_tag, service := range category.JAVATemplate{

            //if strings.Contains(ps_str_result, service_tag) {
			is_match, err := isMatch(pid, service_tag)
			if err != nil {
				logging.Error(err)
				return err
			}
        	if is_match {
				n9e_map[service] = 0
				instance_map[pid] = fmt.Sprintf("%s:::%s", service, strconv.Itoa(port))
                fmt.Println("port:", port, "java_service:", service, "pid:", pid)
                logging.Info("port:", port, "java_service:", service, "pid:", pid)
            }
        }
    }

	category.N9eMap = MergeMap(n9e_map, category.N9eMap)
	//category.ServerMap = MergeMapInt(port_map, category.ServerMap)
	category.InstanceMap = MergeMapInt(instance_map, category.InstanceMap)
	logging.Info("category.N9eMap: ", category.N9eMap)
	fmt.Println("category.N9eMap: ", category.N9eMap)
	fmt.Println("category.InstanceMap", category.InstanceMap)
	return nil

}


func  (category *Category)getServices() error {
	// 1，先通过netstat监控非java服务；
	// 2，rabbit比较特殊，通过ps -ef判断服务特征；
	// 3，其他服务特征明显，本身就能判断，额外从/proc/%d/status获取完整的service_name;
	var out_byte, out_byte_proc []byte
	var err error
	var cmd, cmd_proc *exec.Cmd
	n9e_map := make(map[string]int)
	instance_map := make(map[int]string)

	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.Netstat)
	if out_byte, err = cmd.Output(); err != nil {
		logging.Error(err)
		return err
	}
	out_slice := strings.Split(string(out_byte), "\n")

	logging.Info("out_slice: ", out_slice)
	
	for _, value := range out_slice {

		if len(value) > 0 {

			row_slice := strings.Split(value, " ")
			port, _ := strconv.Atoi(row_slice[1])
			pid, _ := strconv.Atoi(strings.Split(row_slice[0], "/")[0])
			server_feature := strings.Split(row_slice[0], "/")[1]
			service := ""

			// rabbitmq
			// 兼容老版本：erl
			if server_feature == "beam.smp" || server_feature == "erl" {
				// 写死rabbit的特征 -config
				//is_match, err := isMatch(pid, "-config")
				//if err != nil {
				//	return err
				//}
				// 兼容非标准部署 没有 -config
				// -rabbit rabbitmq_server
				is_match2, err := isMatch(pid, "-rabbit")
				if err != nil {
					return err
				}
				if is_match2 {
					service = "beam.smp"
				}
			} else
			{
				proc := fmt.Sprintf("cat /proc/%d/status|grep Name|awk '{print $NF}'", pid)
				logging.Info("proc: ", proc)
				cmd_proc = exec.Command("/bin/sh", "-c", proc)

				if out_byte_proc, err = cmd_proc.Output(); err != nil {
					logging.Error(err)
					return err
				}
				service = strings.TrimSpace(string(out_byte_proc))
				fmt.Println("port:", port, "service:", service, "len(service):", len(service), "pid:", pid)
				logging.Info("port:", port, "service:", service, "len(service):", len(service), "pid:", pid)

				// rabbitmq cli会启动35672到35682之间的端口监听。
				//  /usr/local/rabbitmq/escript/rabbitmqctl cluster_status
				//if len(service) == 0 {
				//	fmt.Println("port:", port, "service:", service, "len(service):", len(service), "pid:", pid)
				//	logging.Error("port:", port, "service:", service, "len(service):", len(service), "pid:", pid)
				//	continue
				//}
				//// 发现一些特别大的端口
				//if port >= 35672 && service == "beam.smp" {
				//	fmt.Println("port:", port, "service:", service, "len(service):", len(service), "pid:", pid)
				//	logging.Error("port:", port, "service:", service, "len(service):", len(service), "pid:", pid)
				//	continue
				//}
			}
			//n9e_map 去重
			if len(service) > 0 {
				n9e_map[service] = 0
				// 获取最小的port
				if _, ok := instance_map[pid]; !ok {
					instance_map[pid] = fmt.Sprintf("%s:::%s", service, strconv.Itoa(port))
				}
			}
		}
	}
	category.N9eMap = n9e_map
	// [INFO][category.go:96]2022/06/15 20:18:44 [category.N9eMap:  map[otter:0 zookeeper:0]
	// category.ServerMap:  map[2088:otter 2089:otter 2090:otter 2091:otter 2092:otter 2093:otter 2094:otter 2095:otter 2096:otter 2181:zookeeper 3888:zookeeper 8080:zookeeper 21687:zookeeper]]
	//category.ServerMap = server_map
	category.InstanceMap = instance_map
	logging.Info("category.N9eMap: ", category.N9eMap)

	return nil

}


func (category *Category)generateUpdateNodes() error {

	// 生成需要插入的n9e branch的记录
	var branch int

	logging.Info("category.N9eMap:", category.N9eMap)
	// 生成待更新的分支

	updateNodes := make(map[int]int)
	for service, _ := range category.N9eMap {

		branch = category.Template[service]
		if branch > 0 {
			logging.Info("branch:", branch)
			updateNodes[branch] = 0
		}
	}
	category.UpdateNodes = updateNodes
	logging.Info("updateNodes:", updateNodes)
	return nil

}



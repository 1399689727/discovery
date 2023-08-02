package anaylze

import (
	"discovery/pkg/setting"
	"fmt"
	"github.com/sirupsen/logrus"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)


type Analyze struct {

	ServiceBranchMap    	 map[string]int	         // service port
	JAVAFeatureServiceMap    map[string]string       // 2181:zookeeper|9092:kafka|11111:canal
	NetstatServiceMap  		 map[string]int		     // service
	PidServicePortMap        map[string][]int        // 出参： pid service = [port01,port02]

}

func (ana *Analyze)Run() (err error) {

	// 生成非java类型的服务；
	err = ana.getStage01()
	if err != nil {
		logrus.Error(err.Error())
		return
	}
	// 生成java类型的服务；
	err = ana.getStage02()
	if err != nil {
		logrus.Error(err.Error())
		return
	}
	return

}

func MergeMapStringIntArray(mObj ...map[string][]int) map[string][]int {
	newObj := map[string][]int{}
	for _, m := range mObj {
		for k, v := range m {
			newObj[k] = v
		}
	}
	return newObj
}

func RemoveDumpliAndSort(slice []int) []int {

	tmp_map := map[int]int{}
	for _, key := range slice {
		_, ok := tmp_map[key]
		if !ok {
			tmp_map[key] = 0
		}
	}
	new_slice := []int{}
	for key, _ := range tmp_map {
		new_slice = append(new_slice, key)
	}
	sort.Ints(new_slice)
	return new_slice
}

func isServiceTag(pid int, service_tag string) (bool, error) {

	var ps_byte_result []byte
	var err error
	// 精确匹配
	ps_cmd := fmt.Sprintf("ps -ef|grep -v grep|grep -w %d", pid)
	logrus.Debug("ps_cmd: ", ps_cmd)
	ps_raw_result := exec.Command("/bin/sh", "-c", ps_cmd)

	if ps_byte_result, err = ps_raw_result.Output(); err != nil {
		logrus.Error(err)
		return false, err
	}
	ps_str_result := strings.TrimSpace(string(ps_byte_result))
	logrus.Debug(fmt.Sprintf("ps_str_result: %s service_tag: %s",ps_str_result, service_tag))
	if strings.Contains(ps_str_result, service_tag) {
		logrus.Debug("yes")
		return true, nil
	} else {
		logrus.Debug("no")
		return false, nil
	}
}

func (ana *Analyze)getStage01() error {

	// 1，先通过netstat监控非java服务；
	// 2，rabbit比较特殊，通过ps -ef判断服务特征；
	// 3，其他服务特征明显，本身就能判断，额外从/proc/%d/status获取完整的service_name;
	var out_byte, out_byte_proc []byte
	var err error
	var cmd, cmd_proc *exec.Cmd
	pid_service_ports_map := make(map[string][]int)

	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.Netstat)
	if out_byte, err = cmd.Output(); err != nil {
		logrus.Error(err.Error())
		return err
	}
	out_slice := strings.Split(string(out_byte), "\n")
	logrus.Debug("out_slice: ", out_slice)
	//fmt.Println("out_slice:", out_slice)

	for _, row := range out_slice {

		if len(row) > 0 {

			row_slice := strings.Split(row, " ")
			port, _ := strconv.Atoi(row_slice[1])
			pid, _ := strconv.Atoi(strings.Split(row_slice[0], "/")[0])
			server_feature := strings.Split(row_slice[0], "/")[1]
			service := ""

			// rabbitmq
			// 兼容老版本：erl
			if server_feature == "beam.smp" || server_feature == "erl" {
				// 写死rabbit的特征 -config
				// 兼容非标准部署 没有 -config
				// -rabbit rabbitmq_server
				is_match2, err := isServiceTag(pid, "-rabbit")
				if err != nil {
					return err
				}
				if is_match2 {
					service = "beam.smp"
				}
			} else
			{
				proc := fmt.Sprintf("cat /proc/%d/status|grep Name|awk '{print $NF}'", pid)
				logrus.Debug("proc: ", proc)
				//fmt.Println(proc)
				cmd_proc = exec.Command("/bin/sh", "-c", proc)

				if out_byte_proc, err = cmd_proc.Output(); err != nil {
					logrus.Error(err.Error())
					return err
				}
				service = strings.TrimSpace(string(out_byte_proc))
				fmt.Println("port:", port, "service:", service, "len(service):", len(service), "pid:", pid)
				logrus.Debug("port:", port, "service:", service, "len(service):", len(service), "pid:", pid)

			}
			//n9e_map 去重
			if len(service) > 0 {

				key := fmt.Sprintf("%s:::%s", strconv.Itoa(pid), service)
				ports := []int{}
				_, ok := pid_service_ports_map[key]
				if ok {
					ports = pid_service_ports_map[key]
				}
				ports = append(ports, port)
				//sort.Ints(ports)
				pid_service_ports_map[key] = RemoveDumpliAndSort(ports)
			}
		}
	}

	ana.PidServicePortMap = MergeMapStringIntArray(pid_service_ports_map, ana.PidServicePortMap)
	logrus.Debug("other.NetstatServiceMap: ", ana.NetstatServiceMap)

	return nil

}

func (ana *Analyze)getStage02() error {

	// 1，先通过netstat监控java服务；
	// 2，java服务看不到service name，所以特征是从ps -ef去匹配配置文件JAVA中的特征判断那些java服务是需要被关注的，已经如果注册到n9e
	var ps_byte_result []byte
	var err error
	var cmd *exec.Cmd
	//n9e_map := make(map[string]int)
	tmp_map := make(map[int][]int)
	pid_service_ports_map := make(map[string][]int)
	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.JavaNetstat)
	if ps_byte_result, err = cmd.Output(); err != nil {
		logrus.Error(err.Error())
		return err
	}
	out_slice := strings.Split(string(ps_byte_result), "\n")

	logrus.Debug("out_slice: ", out_slice)

	for _, value := range out_slice {

		if len(value) > 0 {

			row_slice := strings.Split(value, " ")
			port, err := strconv.Atoi(row_slice[1])
			if err != nil {
				logrus.Error(err.Error())
				return err
			}
			pid, _ := strconv.Atoi(strings.Split(row_slice[0], "/")[0])

			// 获取所有的ports
			_, ok := tmp_map[pid]
			ports := []int{}
			if ok {
				ports =  tmp_map[pid]
			}
			ports = append(ports, port)
			//sort.Ints(ports)
			tmp_map[pid] = RemoveDumpliAndSort(ports)
		}
	}

	for pid, ports := range tmp_map {

		for service_tag, service := range ana.JAVAFeatureServiceMap{

			is_match, err := isServiceTag(pid, service_tag)
			if err != nil {
				logrus.Error(err.Error())
				return err
			}
			if is_match {
				key := fmt.Sprintf("%s:::%s", strconv.Itoa(pid), service)
				pid_service_ports_map[key] = ports
				fmt.Println("ports:", ports, "java_service:", service, "pid:", pid)
				logrus.Debug("ports:", ports, "java_service:", service, "pid:", pid)
			}
		}
	}

	ana.PidServicePortMap = MergeMapStringIntArray(pid_service_ports_map, ana.PidServicePortMap)
	logrus.Info("ana.PidServicePortMap:", ana.PidServicePortMap)
	return nil

}



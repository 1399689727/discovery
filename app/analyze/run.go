package analyze

import (
	"discovery/app/config"
	"discovery/pkg/setting"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

type Analyze struct {
	Config               *config.BaseConfig
	pidServicePortsMap   map[string][]int
	PidServicePortMap    map[string]int // 出参：n9ev3
	IncPidServicePortMap map[string]int // 出参：prometheus
}

func (ana *Analyze) Run() (err error) {

	// 获取配置
	//ana.Config = config
	// 生成非java类型的服务；
	if err = ana.getNonJavaService(); err != nil {
		return
	}
	// 生成java类型的服务；
	if err = ana.getJavaService(); err != nil {
		return
	}
	// 生成服务被监控的唯一端口
	if err = ana.getUniqMonitorPort(); err != nil {
		return
	}
	// 生产服务增量的端口
	if err = ana.getIncService(); err != nil {
		return
	}
	// fix exporter
	tmpPidServicePortMap, err := FixExporters(ana)
	if err != nil {
		return
	}
	// fix exporter pid
	for pidService, port := range tmpPidServicePortMap {
		if _, ok := ana.PidServicePortMap[pidService]; !ok {
			ana.PidServicePortMap[pidService] = port
		}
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

	tmpMap := map[int]int{}
	for _, key := range slice {
		_, ok := tmpMap[key]
		if !ok {
			tmpMap[key] = 0
		}
	}
	newSlice := []int{}
	for key, _ := range tmpMap {
		newSlice = append(newSlice, key)
	}
	sort.Ints(newSlice)
	return newSlice
}

func isServiceTag(pid int, serviceTag string) (bool, error) {

	var psByteResult []byte
	var err error
	// 精确匹配
	psCmd := fmt.Sprintf("ps -ef|grep -v grep|grep -w %d", pid)
	//logger.Debug("ps_cmd: ", ps_cmd)
	psRawResult := exec.Command("/bin/sh", "-c", psCmd)

	if psByteResult, err = psRawResult.Output(); err != nil {

		return false, err
	}
	psStrResult := strings.TrimSpace(string(psByteResult))
	// logger.Debug(fmt.Sprintf("ps_str_result: %s service_tag: %s",ps_str_result, service_tag))
	if strings.Contains(psStrResult, serviceTag) {
		return true, nil
	} else {
		return false, nil
	}
}

func (ana *Analyze) getNonJavaService() error {

	// 1，先通过netstat监控非java服务；
	// 2，rabbit比较特殊，通过ps -ef判断服务特征；
	// 3，其他服务特征明显，本身就能判断，额外从/proc/%d/status获取完整的service_name;
	var outByte, outByteProc []byte
	var err error
	var cmd, cmdProc *exec.Cmd
	pidServicePortsMap := make(map[string][]int)

	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.Netstat)
	if outByte, err = cmd.Output(); err != nil {

		return err
	}
	outSlice := strings.Split(string(outByte), "\n")
	//logger.Debug("out_slice: ", out_slice)
	//fmt.Println("out_slice:", out_slice)

	for _, row := range outSlice {

		if len(row) > 0 {

			rowSlice := strings.Split(row, " ")
			port, _ := strconv.Atoi(rowSlice[1])
			pid, _ := strconv.Atoi(strings.Split(rowSlice[0], "/")[0])
			serverFeature := strings.Split(rowSlice[0], "/")[1]
			service := ""

			// rabbitmq
			// 兼容老版本：erl
			if serverFeature == "beam.smp" || serverFeature == "erl" {
				// 写死rabbit的特征 -config
				// 兼容非标准部署 没有 -config
				// -rabbit rabbitmq_server
				isMatch2, err := isServiceTag(pid, "-rabbit")
				if err != nil {
					return err
				}
				if isMatch2 {
					service = "beam.smp"
				}
			} else {
				proc := fmt.Sprintf("cat /proc/%d/status|grep Name|awk '{print $NF}'", pid)
				//logger.Debug("proc: ", proc)
				//fmt.Println(proc)
				cmdProc = exec.Command("/bin/sh", "-c", proc)

				if outByteProc, err = cmdProc.Output(); err != nil {

					return err
				}
				// tag: kafka_export servie: kafka_exporter
				service = strings.TrimSpace(string(outByteProc))
				//fmt.Printf("%-30s %-5d \n", fmt.Sprintf("%d:::%s", pid,  service), port)

			}
			//n9e_map 去重
			if len(service) > 0 {

				key := fmt.Sprintf("%s:::%s", strconv.Itoa(pid), service)
				ports := []int{}
				_, ok := pidServicePortsMap[key]
				if ok {
					ports = pidServicePortsMap[key]
				}
				ports = append(ports, port)
				//sort.Ints(ports)
				pidServicePortsMap[key] = RemoveDumpliAndSort(ports)
			}
		}
	}

	ana.pidServicePortsMap = MergeMapStringIntArray(pidServicePortsMap, ana.pidServicePortsMap)
	//logger.Debug("other.NetstatServiceMap: ", ana.NetstatServiceMap)
	return nil

}

func (ana *Analyze) getJavaService() error {

	// 1，先通过netstat监控java服务；
	// 2，java服务看不到service name，所以特征是从ps -ef去匹配配置文件JAVA中的特征判断那些java服务是需要被关注的，已经如果注册到n9e
	var psByteResult []byte
	var err error
	var cmd *exec.Cmd
	//n9e_map := make(map[string]int)
	tmpMap := make(map[int][]int)
	pidServicePortsMap := make(map[string][]int)
	cmd = exec.Command("/bin/sh", "-c", setting.AppSetting.JavaNetstat)
	if psByteResult, err = cmd.Output(); err != nil {

		return err
	}
	outSlice := strings.Split(string(psByteResult), "\n")

	for _, value := range outSlice {

		if len(value) > 0 {

			rowSlice := strings.Split(value, " ")
			port, err := strconv.Atoi(rowSlice[1])
			if err != nil {

				return err
			}
			pid, _ := strconv.Atoi(strings.Split(rowSlice[0], "/")[0])

			// 获取所有的ports
			_, ok := tmpMap[pid]
			ports := []int{}
			if ok {
				ports = tmpMap[pid]
			}
			ports = append(ports, port)

			tmpMap[pid] = RemoveDumpliAndSort(ports)
		}
	}
	// java应用拿不到service name，所以通过ps -ef去匹配服务的特征
	for pid, ports := range tmpMap {

		for serviceTag, service := range ana.Config.JAVAFeatureServiceMap {

			isMatch, err := isServiceTag(pid, serviceTag)
			if err != nil {

				return err
			}
			if isMatch {
				key := fmt.Sprintf("%s:::%s", strconv.Itoa(pid), service)
				pidServicePortsMap[key] = ports
				//fmt.Printf("%-30s %-5d \n", fmt.Sprintf("%d:::%s", pid,  service), ports)
			}
		}
	}

	ana.pidServicePortsMap = MergeMapStringIntArray(pidServicePortsMap, ana.pidServicePortsMap)
	//logger.Info("ana.pidServicePortsMap:", ana.pidServicePortsMap)
	return nil

}

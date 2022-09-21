package monitor

import (
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"os/exec"
	"strconv"
	"strings"
)

func (n9e *N9e)UpdateServerPort(cmd_type int) error {

	var cmd *exec.Cmd
	var out_byte []byte
	var err error

	fmt.Println("***************db port monitor*********************")

	// 0 select
	// 1 update
	// 2 force
	// 3 clean

	if cmd_type == 2 || cmd_type == 3 {

		// delete folder
		force_cmd := fmt.Sprintf("/bin/rm -f %s/*", setting.AppSetting.AGENT)
		logging.Info(force_cmd)
		fmt.Println(force_cmd)
		cmd = exec.Command("/bin/sh", "-c", force_cmd)
		//cmd = exec.Command("/bin/sh", "-c", `netstat -tlnp|egrep "codis|redis|mysqld|mongod|haproxy|tidb-|dm-|pd-|tikv-|cdc|2181|11111"|grep -v "127.0.0.1"|awk '{print $7,$4}'`)
		if out_byte, err = cmd.Output(); err != nil {
			logging.Error(err)
			return err
		}
		logging.Info("string(out_byte):", string(out_byte))

	}

	if cmd_type == 1 || cmd_type == 2 {

		// add folder
		add_cmd := fmt.Sprintf("/bin/mkdir -p %s", setting.AppSetting.AGENT)
		logging.Info("command_str: ", add_cmd)
		cmd = exec.Command("/bin/sh", "-c", add_cmd)
		if out_byte, err = cmd.Output(); err != nil {
			logging.Error(err)
			return err
		}
		logging.Info("string(out_byte):", string(out_byte))

		for _, service_port := range n9e.InstanceMap {
			logging.Error("service_port:", service_port)
			service := strings.Split(service_port, ":::")[0]
			port, _ := strconv.Atoi(strings.Split(service_port, ":::")[1])
			command_str := fmt.Sprintf("/bin/echo '%s' > %s/%d_%d", service, setting.AppSetting.AGENT, setting.AppSetting.FREQUENCE, port)
			logging.Info(command_str)
			fmt.Println(command_str)
			cmd = exec.Command("/bin/sh", "-c", command_str)
			if out_byte, err = cmd.Output(); err != nil {
				logging.Error(err)
				return err
			}
			logging.Info("string(out_byte):", string(out_byte))
		}
	}



	return nil
}
package category

import (
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"os/exec"
)


func (category *Category)setN9e() (map[int]int, error) {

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
	//n9e.UpdateNodes = updateNodes
	logging.Info("updateNodes:", updateNodes)
	return updateNodes, nil

}


func (category *Category)setServer(cmd_type int) error {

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

		for port, service := range category.ServerMap {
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
package monitor

import "fmt"


func (n9e *N9e) UpdateN9e(CmdType int) error {

	// 0 select
	// 1 update
	// 2 force
	// 3 clean

	fmt.Println("***************old mount list*********************")
	// 获取在挂的branch，并拿到删除列表；
	n9e.GetNodes()
	if (CmdType == 2 || CmdType == 3) && n9e.HostId > 0 {
		// 删除老挂载
		n9e.deleteNodes()
	}

	if CmdType == 1 || CmdType == 2 {
		n9e.addNodes()
	}
	fmt.Println("***************new mount list*********************")

	err := n9e.GetNodes()
	if err != nil {
		return err
	}
	return nil
}
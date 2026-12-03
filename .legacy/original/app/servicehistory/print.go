package servicehistory

import (
	"discovery/pkg"
	"fmt"
	"sort"
	"strings"
)

func (s *HistoryStore) print() (err error) {

	// 因为服务重启pid会变化，如果discovery不执行 update_force, 文件PidServiceHisFile 同一个端口必然存在多个相同的port
	// 所以IncPidServicePortMap按照port获取需要去除重复
	var keys []int
	printPortServiceMap := make(map[int]string)
	for k, v := range s.FileMap {
		newV := fmt.Sprintf("%s:::%s", strings.Split(k, ":::")[1], strings.Split(k, ":::")[0])
		printPortServiceMap[v] = newV
		keys = append(keys, v)
	}
	sort.Ints(keys)
	keys = pkg.RemoveDuplicates(keys)
	fmt.Println("---------------current service tag---------------")
	for _, k := range keys {
		_, exists := s.newMap[k]
		if exists {
			fmt.Printf("%-5d(new) %-30s \n", k, printPortServiceMap[k])
		} else {
			fmt.Printf("%-5d(old) %-30s \n", k, printPortServiceMap[k])
		}

	}
	return nil
}

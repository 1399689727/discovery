package anaylze

import (
	"discovery/pkg"
	"discovery/pkg/logger"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"sort"
	"strings"
)

type Sink2Disk struct {
	fname 		string
	fileMap 	map[string]int    // file
	currMap     map[string]int    // in
	newMap 		map[int]string    //
}


func (s *Sink2Disk)write() error {

	// 将 JSON 数据写入文件
	f, err := os.OpenFile(s.fname, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", " ")
	// 将 map 编码为 JSON 并写入文件
	err = encoder.Encode(s.fileMap)
	if err != nil {
		return err
	}

	return nil
}

func (s *Sink2Disk)recordInc() error {

	s.newMap = make(map[int]string)
	// 如果文件不存在，返回空
	if !pkg.FileExists(s.fname) {
		s.fileMap = map[string]int{}
		return nil
	}

	jsonData, err := ioutil.ReadFile(s.fname)
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	// 处理文件为空
	if len(jsonData) == 0 {
		s.fileMap = map[string]int{}
		return nil
	}
	err = json.Unmarshal(jsonData, &s.fileMap)
	if err != nil {
		logger.Error("jsonData:", jsonData)
		logger.Error(err.Error())
		return err
	}

	// 当前服务增量更新到fileMap
	for k, v := range s.currMap {

		_, exist := s.fileMap[k]
		if !exist {
			logger.Warn(fmt.Sprintf("new pid_service k: %s v: %d", k, v))
			s.fileMap[k] = v
			s.newMap[v]	= k
		}
	}
	return  nil
}

func (s *Sink2Disk)Delete() error {

	_, err := os.OpenFile(s.fname, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		logger.Error(err.Error())
		return err
	}

	s.fileMap = map[string]int{}
	return nil
}

func (s *Sink2Disk)Update() error {
	
	err := s.recordInc()
	if err != nil {
		logger.Error(err.Error())
		return err
	}

	err = s.write()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	// 打印结果
	err = s.print()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	return nil
}

func (s *Sink2Disk)UpdateForce() error {

	s.fileMap = s.currMap

	err := s.write()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	return nil
}

func (s *Sink2Disk)Query() error {

	err := s.recordInc()
	if err != nil {
		logger.Error(err.Error())
		return err
	}

	err = s.print()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	return nil
}

func (s *Sink2Disk)print() (err error){

	var keys []int
	printPortServiceMap := make(map[int]string)
	for k, v := range s.fileMap {
		new_v := fmt.Sprintf("%s:::%s", strings.Split(k, ":::")[1], strings.Split(k, ":::")[0])
		printPortServiceMap[v] = new_v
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

package servicehistory

import (
	"discovery/pkg"
	"discovery/pkg/logger"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
)

type HistoryStore struct {
	fname   string
	currMap map[string]int // 当前的服务
	newMap  map[int]string // 新增的服务
	FileMap map[string]int // 文件中的服务
}

func NewHistoryStore(fname string, currMap map[string]int) *HistoryStore {
	return &HistoryStore{
		fname:   fname,
		currMap: currMap,
	}
}

func (s *HistoryStore) write() error {

	// 将 JSON 数据写入文件
	f, err := os.OpenFile(s.fname, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", " ")
	// 将 map 编码为 JSON 并写入文件
	err = encoder.Encode(s.FileMap)
	if err != nil {
		return err
	}

	return nil
}

func (s *HistoryStore) recordInc() error {

	s.newMap = make(map[int]string)
	// 如果文件不存在，返回空
	if !pkg.FileExists(s.fname) {
		s.FileMap = map[string]int{}
		return nil
	}

	jsonData, err := ioutil.ReadFile(s.fname)
	if err != nil {

		return err
	}
	// 处理文件为空
	if len(jsonData) == 0 {
		s.FileMap = map[string]int{}
		return nil
	}
	err = json.Unmarshal(jsonData, &s.FileMap)
	if err != nil {
		logger.Error("jsonData:", jsonData)

		return err
	}

	// 当前服务增量更新到FileMap
	for k, v := range s.currMap {
		_, exist := s.FileMap[k]
		if !exist {
			logger.Warn(fmt.Sprintf("new k: %s v: %d", k, v))
			s.FileMap[k] = v
			s.newMap[v] = k
		}
	}
	return nil
}

func (s *HistoryStore) Delete() error {

	s.FileMap = map[string]int{}
	s.write()
	// 关心执行后结果
	if err := s.print(); err != nil {
		return err
	}
	return nil
}

func (s *HistoryStore) Update() error {

	if err := s.recordInc(); err != nil {
		return err
	}

	if err := s.write(); err != nil {
		return err
	}
	// 关心执行后结果
	if err := s.print(); err != nil {
		return err
	}
	return nil
}

func (s *HistoryStore) UpdateForce() error {

	if err := s.Delete(); err != nil {
		return err
	}
	if err := s.Update(); err != nil {
		return err
	}
	return nil
}

func (s *HistoryStore) Query() error {

	if err := s.recordInc(); err != nil {
		return err
	}
	// 关心执行后结果
	if err := s.print(); err != nil {
		return err
	}

	return nil
}

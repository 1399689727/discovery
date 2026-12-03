package telegraf

import (
	"discovery/pkg"
	"discovery/pkg/logger"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
)

type PortTag struct {
	Cluster      string `json:"cluster"`
	BusinessUnit string `json:"bu"`
	Important    int    `json:"important"`
}

type TagStore struct {
	fname                string
	data                 map[int]PortTag
	IncPidServicePortMap map[string]int
}

func (s *TagStore) Run() (fileMap map[int]PortTag, err error) {

	dba := NewDBAPlatform(s.IncPidServicePortMap)
	// 如果dba为空，说明配置文件中没有配置DBAURL或DBATOKEN
	if dba != nil {

		err = dba.Register()
		if err != nil {
			return nil, err
		}
		s.data = dba.OutData
		err = s.write()
		if err != nil {
			logger.Error(err.Error())
			return nil, errors.New("write tags file error")
		}

	}

	err = s.read()
	if err != nil {
		logger.Error(err.Error())
		return nil, errors.New("read cluster info error")
	}
	return s.data, nil

}

func (s *TagStore) write() (err error) {

	// 将 JSON 数据写入文件
	f, err := os.OpenFile(s.fname, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return
	}
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", " ")
	// 将 map 编码为 JSON 并写入文件
	err = encoder.Encode(s.data)
	if err != nil {
		return
	}
	logger.Debug(fmt.Sprintf("write %s succeed", s.fname))
	return nil
}

func (s *TagStore) read() (err error) {

	// 如果文件不存在，返回空
	if !pkg.FileExists(s.fname) {
		s.data = map[int]PortTag{}
		return nil
	}

	jsonData, err := ioutil.ReadFile(s.fname)
	if err != nil {
		return
	}
	// 处理文件为空
	if len(jsonData) == 0 {
		s.data = map[int]PortTag{}
		return nil
	}
	err = json.Unmarshal(jsonData, &s.data)
	if err != nil {
		logger.Error("jsonData:", jsonData)
		logger.Error(err.Error())
		return
	}
	logger.Debug(fmt.Sprintf("read %s succeed", s.fname))
	return nil
}

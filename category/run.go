package category

import (
	"git.tigerbrokers.net/sunlong/discovery/monitor"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
)

func (category Category)Run(n9e *monitor.N9e) error {


	// 同步监控列表
	category.Template = n9e.Template
	// 同步手工维护列表
	category.ManualTemplate = n9e.ManualTemplate
	// 更新监控的JAVA列表
	category.JAVA()

	// 生成非java类型的服务；
	err := category.getServices()
	if err != nil {
		logging.Error(err.Error())
	}

	// 生成java类型的服务；
	err = category.getJavaServices()
	if err != nil {
		logging.Error(err.Error())
	}

	// 更新n9e对象;
	err = category.generateUpdateNodes()
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	// 数据传递
	n9e.UpdateNodes = category.UpdateNodes
	//n9e.ServerMap = category.ServerMap
	n9e.InstanceMap = category.InstanceMap

	return nil

}
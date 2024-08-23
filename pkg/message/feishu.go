package message

import (
	"discovery/pkg/logger"
	"discovery/pkg/setting"
	"fmt"
	"net/http"
	"strings"
)


func removeNewlines(s string) string {
	return strings.ReplaceAll(s, "\n", "\\n")
}

func Feishu(msg string) error {
	// 注意：飞书丢固定信息会好一些。
	if len(msg) == 0 {
		logger.Warn("msg is empty stop send to feishu")
		return nil
	}
	// Content 是 string 类型， JSON 结构需要转义。可以先构造一个结构体，然后使用 JSON 序列化转成 string 类型，也可以通过已有的网页 JSON 转换工具进行转义。
	contentType := "application/json"
	apiUrl := fmt.Sprintf("https://open.feishu.cn/open-apis/bot/v2/hook/%s", setting.AppSetting.Feishu)
	// data
	// 如果需要文本中进行换行，需要增加转义
	msg = removeNewlines(msg)
	logger.Warn(msg)
	msg = fmt.Sprintf("[%s] discovery_alert: %s", setting.AppSetting.IP, msg)
	sendData := `{
		"msg_type": "text",
		"content": {"text": "` + msg + `"}
	}`
	// request
	result, err := http.Post(apiUrl, contentType, strings.NewReader(sendData))
	defer result.Body.Close()
	if err != nil {
		logger.Error("send feishu failed")
		logger.Error(err)
		return err
	} else {
		logger.Warn("send feishu success")
	}
	return nil
}
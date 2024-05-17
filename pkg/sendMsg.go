package pkg

import (
	"discovery/pkg/setting"
	"fmt"
	"net/http"
	"strings"
)

func SendMsg(msg string) error {
	// json
	contentType := "application/json"
	apiUrl := fmt.Sprintf("https://open.feishu.cn/open-apis/bot/v2/hook/%s", setting.AppSetting.Feishu)
	// data
	msg = fmt.Sprintf("[%s] discovery_err: %s)", setting.AppSetting.IP, msg)
	sendData := `{
		"msg_type": "text",
		"content": {"text": "` + msg + `"}
	}`
	// request
	result, err := http.Post(apiUrl, contentType, strings.NewReader(sendData))
	if err != nil {
		fmt.Printf("post failed, err:%v\n", err)
		return err
	}
	defer result.Body.Close()
	return nil
}
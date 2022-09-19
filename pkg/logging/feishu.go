package logging

import (
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
	"net/http"
	"strings"
)

func SendMsg(msg string) {
	// json
	contentType := "application/json"
	apiUrl := fmt.Sprintf("https://open.feishu.cn/open-apis/bot/v2/hook/%s", setting.AppSetting.Feishu)
	// data
	sendData := `{
		"msg_type": "text",
		"content": {"text": "` + "消息通知:" + msg + `"}
	}`
	// request
	result, err := http.Post(apiUrl, contentType, strings.NewReader(sendData))
	if err != nil {
		fmt.Printf("post failed, err:%v\n", err)
		return
	}
	defer result.Body.Close()

}


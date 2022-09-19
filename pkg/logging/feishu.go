package logging

import (
	"fmt"
	"net/http"
	"strings"
)

func SendMsg(msg string) {
	// json
	contentType := "application/json"
	apiUrl := "https://open.feishu.cn/open-apis/bot/v2/hook/ed214aed-a865-4e14-9a33-0c939e3f4054"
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


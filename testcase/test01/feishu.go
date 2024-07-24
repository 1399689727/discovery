package main

import (
	"flag"
	"fmt"
	"net/http"
	"strings"
)

func sendMsg(apiUrl, msg string) error {
	// json
	contentType := "application/json"
	// data
	sendData := `{
		"msg_type": "text",
		"content": {"text": "` + "消息通知:" + msg + `"}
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

func main() {
	// webhook地址
	var webhookUrl string
	// 消息内容
	var message string

	flag.StringVar(&webhookUrl, "u", "", "飞书webhook地址")
	flag.StringVar(&message, "s", "", "需要发送的消息内容")

	flag.Parse()
	//flag.Usage()
	err := sendMsg(webhookUrl, message)
	if err != nil {
		fmt.Println(err.Error())
	}
}

// https://open.feishu.cn/open-apis/bot/v2/hook/b822efda-3641-4469-acb1-f3ec87204143
// go run feishu.go -s "test" -u  "https://open.feishu.cn/open-apis/bot/v2/hook/b822efda-3641-4469-acb1-f3ec87204143"
// go run feishu.go -s "/bin/rm: cannot remove ‘/usr/local/n9e-agent/etc/port/aaa’: Is a directory" -u  "https://open.feishu.cn/open-apis/bot/v2/hook/ed214aed-a865-4e14-9a33-0c939e3f4054"
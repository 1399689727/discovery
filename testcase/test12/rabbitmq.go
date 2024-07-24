package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	url := "http://10.68.37.168:15672/api/overview"
	username := "n9e_monitor"
	//password := "vkwticsjya9KFhoewit1xdFFslbJjoaz"
	password := "vkwticsjya9KFhoewit1xdFFslbJjoa"
	// 创建 HTTP 客户端
	client := &http.Client{}

	// 创建 HTTP 请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("创建请求失败:", err)
		return
	}

	// 设置 Basic 认证信息
	req.SetBasicAuth(username, password)

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("发送请求失败:", err)
		return
	}
	defer resp.Body.Close()

	// 读取响应内容
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("读取响应内容失败:", err)
		return
	}

	// 打印响应状态码和内容
	fmt.Println("响应状态码:", resp.StatusCode)
	fmt.Println("响应内容:", string(body))
}
package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	// 设置请求的URL
	url := "http://172.30.75.37:8848/actuator/prometheus"

	// 发送GET请求
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error making GET request:", err)
		return
	}
	defer resp.Body.Close() // 确保在函数结束时关闭响应体

	// 检查HTTP响应状态码
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: received non-200 status code: %d\n", resp.StatusCode)
		return
	}

	// 读取响应体
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}

	// 打印响应状态和响应体
	fmt.Println(string(body))
}

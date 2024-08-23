package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	version := "3.2.5"


	// 编译正则表达式
	re := regexp.MustCompile(`[0-9]+`)

	// 提取所有匹配的数字
	matches := re.FindAllString(version, -1)

	var result strings.Builder
	// 打印结果
	for _, match := range matches {
		fmt.Println(match)
		result.WriteString(match)
	}
	fmt.Println(result.String())  // 输出: 10050

}


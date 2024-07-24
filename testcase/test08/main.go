package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
)

//func WriteMapToFile(fname string, myMap map[string]int) error {
//
//	// 将 map 转换为 JSON 格式
//	jsonData, err := json.MarshalIndent(myMap, "", "  ")
//	if err != nil {
//		fmt.Println("Error marshaling map:", err)
//		return err
//	}
//
//	// 将 JSON 数据写入文件
//	err = ioutil.WriteFile(fname, jsonData, 0644)
//	if err != nil {
//		fmt.Println("Error writing to file:", err)
//		return err
//	}
//
//	fmt.Println("Map has been written to file successfully.")
//	return nil
//}

func WriteMapToFile(fname string, myMap map[string]int) error {

	// 将 map 转换为 JSON 格式
	//fmt.Println("1")
	//jsonData, err := json.MarshalIndent(myMap, "", "  ")
	//if err != nil {
	//	fmt.Println("Error marshaling map:", err)
	//	return err
	//}

	fmt.Println("2")
	// 将 JSON 数据写入文件
	f, err := os.OpenFile(fname, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return err
	}
	fmt.Println("3")
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", " ")
	// 将 map 编码为 JSON 并写入文件
	err = encoder.Encode(myMap)
	if err != nil {
		fmt.Println("Encode error:", err.Error())
		return err
	}

	fmt.Println("Map has been written to file successfully.")
	return nil
}


func readMapFromFile(fname string) (myMap map[string]int, err error) {
	// 从文件读取 JSON 数据
	jsonData, err := ioutil.ReadFile(fname)
	if err != nil {
		fmt.Println("Error reading from file:", err)
		return myMap, err
	}
	// 将 JSON 数据转换回 map
	//var myMap map[string]int
	err = json.Unmarshal(jsonData, &myMap)
	if err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return myMap, err
	}
	return  myMap, nil
}


func main() {

	// 创建一个示例 map
	myMap := map[string]int{
		"one": 1,
		"two": 2,
		"three": 3,
	}

	err := WriteMapToFile("map.json", myMap)
	if err != nil {
		fmt.Println("WriteMapToFile err")
		os.Exit(1)
	}

	newMap, err := readMapFromFile("map.json")

	if err != nil {
		// 输出 map
		fmt.Println("Map has been read from file successfully:")
		os.Exit(1)
	}

	for key, value := range newMap {
		fmt.Printf("%s: %d\n", key, value)
	}
	fmt.Println("finish...")


}

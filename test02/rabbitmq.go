package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)


func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

func main() {

	// RabbitUserPwd = n9e_monitor:::vkwticsjya9KFhoewit1xdFFslbJjoaz
	// curl -u n9e_monitor:vkwticsjya9KFhoewit1xdFFslbJjoaz 172.30.65.67:15672/api/overview
	// curl 172.30.65.67:15692/metrics
	//conn, err := amqp.Dial("amqp://n9e_monitor:vkwticsjya9KFhoewit1xdFFslbJjoaz@172.30.65.67:5672/")
	//if err != nil {
	//	log.Println("failed to connect to rabbitmq")
	//	os.Exit(1)
	//}
	//defer conn.Close()
	//fmt.Print("success connect to rabbitmq")

	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36

	// curl -u n9e_monitor:vkwticsjya9KFhoewit1xdFFslbJjoaz 172.30.65.67:15672/api/overview

	client := http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, "172.30.65.67:15672/api/overview", http.NoBody)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	req.SetBasicAuth("n9e_monitor", "vkwticsjya9KFhoewit1xdFFslbJjoaz")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err.Error())
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err.Error())
	}
	fmt.Println(resBody)

}
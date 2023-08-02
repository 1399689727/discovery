package main

import (
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

func main () {

	//user="monitor"
	//password="e7yungtztj7rcEaecMe"

	context.Background()
	option :=  options.Client().ApplyURI("mongodb://zbxmonitor:e7yungtztj7rcEaecMe@172.30.65.37:27017/admin").SetConnectTimeout(5*time.Second)
	client, err := mongo.Connect(context.TODO(), option)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	err = client.Ping(context.TODO(),nil)

	if err != nil {
		fmt.Println(err.Error())
		return
	}
	fmt.Println("ping succeed")



}
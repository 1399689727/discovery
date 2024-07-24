package main

import (
	"fmt"
	"github.com/Shopify/sarama"
	"strings"
)


type Broker struct {
	BrokerID 	 int32
	Rack string
	Addr string
}


func GetAllBrokers(server_port string) (map[int32]*Broker, error) {

	var err error
	server_ports := strings.Split(server_port, ",")
	ad, err := sarama.NewClusterAdmin(server_ports, nil)
	if err != nil {
		return nil, err
	}
	_brokers, _, err := ad.DescribeCluster()
	if err != nil {
		return nil, err
	}
	brokers := make(map[int32]*Broker)
	for _, x := range _brokers {
		b := &Broker{}
		b.BrokerID = x.ID()
		b.Rack = x.Rack()
		b.Addr = x.Addr()
		brokers[b.BrokerID] = b
	}
	return brokers, nil
}

func main() {
	bs, err := GetAllBrokers("172.30.65.67:9092")
	if err != nil {
		fmt.Print(err)
	}
	fmt.Println(bs)
	for _, j := range bs {
		fmt.Println(j)
	}
}
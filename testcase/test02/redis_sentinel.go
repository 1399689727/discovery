package main

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"os"
)


type RedisSentinel struct {
	Sen *redis.SentinelClient
	Ctx context.Context
	Masters []string
}


func (rs *RedisSentinel)getMasters() (err error) {

	masters, err := rs.Sen.Masters(rs.Ctx).Result()
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	// fmt.Print(masters)

	for _, x := range masters {
		//fmt.Printf("%T",x)
		ids, oks := x.(map[interface{}]interface{})
		//fmt.Println(oks)
		if oks {
			//fmt.Printf("%T",ids["name"])
			//fmt.Println(ids["name"])
			name, ok := ids["name"].(string)
			if ok {
				rs.Masters = append(rs.Masters, name)
			}
		}
	}
	fmt.Println(rs.Masters)
	return
}

func (rs *RedisSentinel)getSentinels(master string) (err error) {

	sens, err := rs.Sen.Sentinels(rs.Ctx, master).Result()
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	//fmt.Print(masters)

	for _, x := range sens {
		//fmt.Printf("%T", x)
		fmt.Println(fmt.Sprintf("master:%s %s:%s",master, x["ip"], x["port"]))
	}
	return
	//fmt.Println(rs.Masters)
}

func (rs *RedisSentinel)getReplicas(master string)(err error) {

	m, err := rs.Sen.Master(rs.Ctx, master).Result()
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	fmt.Println(fmt.Sprintf("master:%s %s:%s",master, m["ip"], m["port"]))


	replicas, err := rs.Sen.Replicas(rs.Ctx, master).Result()
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	//fmt.Println(replicas)
	for _, rep := range replicas {
		fmt.Println(fmt.Sprintf("master:%s %s:%s",master, rep["ip"], rep["port"]))
	}
	//fmt.Println(fmt.Sprintf("replicas:%s %s:%s",master, rep["ip"], m["port"]))
	return
}

func main() {


	//sentinel := redis.NewSentinelClient(&redis.Options{
	//	Addr: "172.30.65.67:26390",
	//})

	//sentinel := redis.NewSentinelClient(&redis.Options{
	//	Addr: "172.30.65.67:26390",
	//})

	rs := &RedisSentinel{}
	rs.Ctx = context.Background()
	rs.Sen = redis.NewSentinelClient(&redis.Options{
		//Addr: "172.30.65.69:26390",
		Addr: "10.9.10.18:26390",
	})
	defer rs.Sen.Close()

	rs.Sen.Ping(rs.Ctx)
	// [[name mymaster_test ip 172.30.65.68 port 6390 runid 0bda53b8cbba53cb42496df0a6cdc9d820226709 flags master link-pending-commands -2 link-refcount 1 last-ping-sent 0 last-ok-ping-reply 706 last-ping-reply 706 down-after-milliseconds 15000 info-refresh 4203 role-reported master role-reported-time 413218196 config-epoch 6 num-slaves 3 num-other-sentinels 3 quorum 2 failover-timeout 180000 parallel-syncs 1 notification-script /data0/scripts/install/notify.sh]]

	err := rs.getMasters()
	if err != nil {
		log.Println(err.Error())
		os.Exit(1)
	}
	for _, master := range rs.Masters {
		//rs.getSentinels(master)
		rs.getReplicas(master)
	}

	//rs.Sen.Sentinels(rs.Ctx).Result()
}
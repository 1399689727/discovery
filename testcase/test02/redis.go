package main


import (
	"bytes"
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/toolkits/pkg/file"
	"os"
	"os/exec"
	"strings"
)


// https://redis.uptrace.dev/guide/go-redis-sentinel.html#redis-server-client

//https://github.com/redis/go-redis/issues/2457
// vendor/github.com/redis/go-redis/v9/internal/hscan/structmap.go:89:23: undefined: reflect.Pointer #2457
//Possible Solution
//update https://github.com/redis/go-redis/blob/master/internal/hscan/structmap.go#L92 as shown below
//isPtr := v.Kind() == reflect.Ptr





func main() {

	var err error
	ctx := context.Background()
	//sentinel := redis.NewSentinelClient(&redis.Options{
	//	Addr: "172.30.65.67:26390",
	//})

	//sentinel := redis.NewSentinelClient(&redis.Options{
	//	Addr: "172.30.65.67:26390",
	//})

	rdb := redis.NewClient(&redis.Options{
		Addr: "172.30.65.69:6390",
		Password: "xxxxxxxxxxxxxx123",
		DB: 0,
	})
	defer rdb.Close()
	_, err = rdb.Do(ctx, "ping").Result()
	if err != nil {
		logrus.Error("ping:", err.Error())
		os.Exit(-1)
	}
	//m,  err := sentinel.Masters(ctx).Result()
	//if err != nil {
	//	logrus.Error(err.Error())
	//}
	//fmt.Println("m:", m)

	config_file := fmt.Sprintf("/etc/redis_%d.conf", 6390)
	if file.IsExist(config_file) {
		redis_pass := fmt.Sprintf("cat %s|grep requirepass|tail -1|awk '{print $2}'", config_file)
		cmd := exec.Command("bash", "-c", redis_pass)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err = cmd.Run()
		outStr, errStr := strings.ReplaceAll(string(stdout.Bytes()),"\"",""), string(stderr.Bytes())
		if err != nil {
			logrus.Error("cmd.Run() failed with %s\n", errStr)
			os.Exit(-1)
		}
		fmt.Println(outStr)
	} else {
		fmt.Println(config_file, " not exists.")
	}

}
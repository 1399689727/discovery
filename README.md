

#### 参数：

-c 是否强制，
默认为0
0，不强制   
1，删除后，重新生成
2，只删除

```
go run main.go -c 0
go run main.go -c 1
go run main.go -c 2
 ```


#### 功能描述：  

依赖n9e，支持codis、redis、mysql、mongo、haproxy、tidb组件、kafka、zookeeper等数据库及中间件。   

注意：我们只自动维护db的分支，别的分支包含db的机器不维护。比如：omnibus单独维护的db机器列表。
  
1，自动维护数据库端口的存活，并告警。   
2，自动维护N9E DB主分支下各个数据库类型的子分支。   
 
#### 逻辑

生成需要监控的服务

1，更新server存活监控；

生成UpdatesServers，同步到n9e那边 

生成server存活监控
                                     
        

2，更新n9e性能监控；
 
n9e获取id，根据UpdatesServers
  

#### 编译


export GOOS=linux
export GOARCH=amd64
go build main.go


#### bug fix


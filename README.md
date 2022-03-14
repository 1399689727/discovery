

#### 参数：

-f 是否强制，默认为0：不强制   
1：强制重新维护，下线服务后可强制刷新，会更新N9的对应分支。

```
go run main.go -f 1  
 ```


#### 功能描述：  

依赖n9e，支持codis、redis、mysql、mongo、haproxy、tidb组件、kafka、zookeeper等数据库及中间件。   

注意：我们只自动维护db的分支，别的分支包含db的机器不维护。比如：omnibus单独维护的db机器列表。
  
1，自动维护数据库端口的存活，并告警。   
2，自动维护N9E DB主分支下各个数据库类型的子分支。   
  

#### 编译


export GOOS=linux
export GOARCH=amd64
go build main.go
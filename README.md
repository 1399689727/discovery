

#### 参数：

-c 是否强制，
默认为0
// 0 select
// 1 update
// 2 force
// 3 clean

```
go run main.go -c 0

 ```

注意：为避免配置文件相对路径，配置文件放到/etc/discovery.ini

#### 功能描述：  

范围
1，依赖n9e，支持codis、redis、mysql、mongo、haproxy、tidb、kafka、zookeeper等。  
2，我们只自动维护db的分支。别的分支不维护。比如：omnibus单独维护的db机器列表。
  
功能  
1，自动维护数据库端口的存活，并告警。   
2，自动维护N9E DB主分支下各个数据库类型的子分支。   
 
 

#### 编译


export GOOS=linux  
export GOARCH=amd64  
go build main.go  


#### bug fix


curl https://n9e-cn.tigerbrokers.net

canal:

11111端口没有监控；

old

172.29.49.106
172.31.49.28






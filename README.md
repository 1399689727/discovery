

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


[root@GZ-VM-30-65-68 ~]# cd /data0/scripts/install//discovery/; /data0/scripts/install//discovery/discovery -f 1
command_str:  /bin/rm -f /usr/local/n9e-agent/etc/port/*
**********************************************************
command_str:  /bin/echo 'mysqld' > /usr/local/n9e-agent/etc/port/30_3306
panic: runtime error: index out of range [0] with length 0

goroutine 1 [running]:
git.tigerbrokers.net/sunlong/discovery/n9e.(*Server).GetId(0xc00010fec8, 0x0, 0x0)
	/root/discovery/n9e/client.go:124 +0xa3a
main.main()
	/root/discovery/main.go:43 +0x32e
[root@GZ-VM-30-65-68 discovery]# cd /usr/local/n9e-agent/etc/port/
[root@GZ-VM-30-65-68 port]# ;s
-bash: syntax error near unexpected token `;'
[root@GZ-VM-30-65-68 port]# ls
30_3306
[root@GZ-VM-30-65-68 port]#  /bin/echo 'mysqld' > /usr/local/n9e-agent/etc/port/30_3306
[root@GZ-VM-30-65-68 port]# ls
30_3306
[root@GZ-VM-30-65-68 port]# cat 30_3306
mysqld
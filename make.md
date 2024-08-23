export GOOS=linux
export GOARCH=amd64  
go build main.go
rm -f discovery
mv main discovery


# scp discovery root@172.30.65.35:/root
# scp discovery root@172.30.65.36:/root
# scp discovery root@172.30.65.37:/data0/scripts/install/discovery/
# scp discovery root@172.30.65.37:/data0/scripts/ansible_base/tool_command
# scp discovery root@172.30.65.37:/tmp

# cp discovery /Users/wecash/go/dba_tools/ansible/ansible_base/tool_command
# scp discovery root@172.30.65.69:/data0/scripts/install/discovery/
# scp discovery root@172.30.65.67:/data0/scripts/install/discovery/
# scp discovery root@10.68.37.168:/root
# scp discovery root@10.68.37.169:/root
# scp discovery root@10.68.37.170:/root
# scp discovery root@10.68.36.119:/data0/scripts/install/discovery/discovery
# scp discovery root@172.30.64.44:/root
# scp discovery root@10.68.36.118:/root
# scp discovery root@10.68.37.165:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.37.174:/data0/scripts/install/discovery/discovery
# scp discovery root@172.30.73.153:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.37.154:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.37.151:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.8.146:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.37.179:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.37.146:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.9.41:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.37.146:/data0/scripts/install/discovery/discovery
# scp discovery root@10.68.37.174:/data0/scripts/install/discovery/discovery
# scp discovery root@10.77.4.97:/data0/scripts/install/discovery/discovery
# scp discovery root@10.20.128.32:/data0/scripts/install/discovery/discovery
# scp discovery root@192.168.146.91:/data0/scripts/install/discovery/discovery
# scp discovery root@172.30.65.22:/tmp
# scp discovery root@172.30.65.22:/data0/scripts/install/discovery/discovery
# scp discovery root@172.17.101.19:/data0/scripts/install/discovery/discovery
# scp discovery root@172.31.222.252:/data0/scripts/install/discovery/discovery
# scp discovery root@10.7.13.54:/data0/scripts/install/discovery/discovery


scp discovery root@172.30.75.21:/root
scp discovery root@172.30.75.22:/data0/scripts/install/discovery/

29 * * * * (/data0/scripts/install/discovery/discovery update)

## 10.68.37.154/24

测试
/usr/bin/telegraf -config /etc/telegraf/telegraf.conf -config-directory /etc/telegraf/telegraf.d

## 10.68.36.118


export GOOS=linux
export GOARCH=amd64  
go build main.go
rm -f discovery
mv main discovery


# scp discovery root@172.30.65.35:/root
# scp discovery root@172.30.65.36:/root
# scp discovery root@172.30.65.37:/data0/scripts/install/discovery/
# scp discovery root@172.30.65.37:/data0/scripts/ansible_base/tool_command
# scp discovery root@172.17.133.191:/data0/scripts/install/discovery/
# scp discovery root@10.23.107.89:/data0/scripts/install/discovery/
# scp discovery root@10.20.128.42:/data0/scripts/install/discovery/

# cp /data0/scripts/ansible_base/tool_command/discovery /data0/scripts/install/discovery/
# 172.30.65.37
# scp /data0/scripts/ansible_base/tool_command/discovery root@10.23.9.30:/data0/scripts/install/discovery/
# scp /data0/scripts/ansible_base/tool_command/discovery root@10.11.9.69:/data0/scripts/install/discovery/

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
# scp discovery root@172.28.48.25:/data0/scripts/install/discovery/discovery
# scp discovery root@10.7.22.14:/data0/scripts/install/discovery/
# scp discovery root@10.9.10.122:/data0/scripts/install/discovery/
# scp discovery root@10.7.22.88:/data0/scripts/install/discovery/
# scp discovery root@10.116.105.197:/data0/scripts/install/discovery/
# scp discovery root@172.30.75.22:/data0/scripts/install/discovery/


scp discovery root@172.30.75.21:/root
scp discovery root@172.30.75.22:/data0/scripts/install/discovery/

29 * * * * (/data0/scripts/install/discovery/discovery update)

## 10.68.37.154/24

测试
/usr/bin/telegraf -config /etc/telegraf/telegraf.conf -config-directory /etc/telegraf/telegraf.d

## 10.68.36.118


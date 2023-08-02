export GOOS=linux  
export GOARCH=amd64  
go build main.go  
rm -f discovery
mv main discovery
# scp discovery root@172.30.65.37:/tmp
# scp discovery root@172.30.65.69:/data0/scripts/install/discovery/
# scp discovery root@172.30.65.67:/data0/scripts/install/discovery/
scp discovery root@172.30.75.21:/data0/scripts/install/discovery/
scp discovery root@172.30.75.22:/data0/scripts/install/discovery/
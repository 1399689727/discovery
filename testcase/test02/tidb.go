package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/sirupsen/logrus"
	"log"
)

// 10.8.20.46	tidb-server	257019	4000,10080
// TiDB HTTP API
// url http://127.0.0.1:10080/status
// TiDBIP is the ip of the TiDB server. 10080 is the default status port, and you can edit it in tidb.toml when starting the TiDB server.
// Get all metrics of TiDB
//
// curl http://10.9.11.154:10080/metrics
// select *from INFORMATION_SCHEMA.cluster_info;

//+------+-------------------+-------------------+---------+------------------------------------------+---------------------------+----------------------+-----------+
//| TYPE | INSTANCE          | STATUS_ADDRESS    | VERSION | GIT_HASH                                 | START_TIME                | UPTIME               | SERVER_ID |
//+------+-------------------+-------------------+---------+------------------------------------------+---------------------------+----------------------+-----------+
//| tidb | 10.9.10.125:4000  | 10.9.10.125:10080 | 5.2.3   | da1c21fd45a4ea5900ac16d2f4a248143f378d18 | 2022-10-11T19:55:10+08:00 | 1339h43m7.254111658s |         0 |
//| tidb | 10.9.10.118:4000  | 10.9.10.118:10080 | 5.2.3   | da1c21fd45a4ea5900ac16d2f4a248143f378d18 | 2022-10-11T19:55:10+08:00 | 1339h43m7.254114459s |         0 |
//| pd   | 10.9.10.125:2379  | 10.9.10.125:2379  | 5.2.3   | 02139dc2a160e24215f634a82b943b2157a2e8ed | 2022-11-18T10:50:03+08:00 | 436h48m14.25411928s  |         0 |
//| pd   | 10.9.10.117:2379  | 10.9.10.117:2379  | 5.2.3   | 02139dc2a160e24215f634a82b943b2157a2e8ed | 2022-11-18T10:50:12+08:00 | 436h48m5.254120592s  |         0 |
//| pd   | 10.9.10.118:2379  | 10.9.10.118:2379  | 5.2.3   | 02139dc2a160e24215f634a82b943b2157a2e8ed | 2022-11-18T10:50:06+08:00 | 436h48m11.254121777s |         0 |
//| tikv | 10.9.10.125:20160 | 10.9.10.125:20180 | 5.2.3   | 06c9f18c05ff95357b38945c8839e09e19e343dd | 2022-10-11T19:55:08+08:00 | 1339h43m9.254122869s |         0 |
//| tikv | 10.9.10.118:20160 | 10.9.10.118:20180 | 5.2.3   | 06c9f18c05ff95357b38945c8839e09e19e343dd | 2022-10-11T19:55:08+08:00 | 1339h43m9.254124096s |         0 |
//| tikv | 10.9.10.117:20160 | 10.9.10.117:20180 | 5.2.3   | 06c9f18c05ff95357b38945c8839e09e19e343dd | 2022-10-11T19:55:08+08:00 | 1339h43m9.254125161s |         0 |
//+------+-------------------+-------------------+---------+------------------------------------------+---------------------------+----------------------+-----------+




type TNODE struct {
	TYPE    		 string
	INSTANCE 		 string
	VERSION  		 string
}

func GetTiCluster(user string, pass string, ip string, port int) (map[string]*TNODE, error) {

	cluster := map[string]*TNODE{}
	MyConnStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", user, pass, ip, port, "information_schema")
	db, err := sql.Open("mysql", MyConnStr)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}
	sql := fmt.Sprintf("select type, instance, version from INFORMATION_SCHEMA.cluster_info;")
	fmt.Println(sql)

	rows, err := db.Query(sql)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	for rows.Next() {

		s := TNODE{}
		if err := rows.Scan(&s.TYPE, &s.INSTANCE, &s.VERSION); err != nil {
			log.Fatal(err)
			return nil, err
		}
		//fmt.Println(s)
		cluster[s.INSTANCE] = &s
	}

	return cluster, nil
}

func main () {
	// 172.28.88.14:3306
	// 172.30.65.67", 3306
	c, err := GetTiCluster("dba", "a0d196ebf12968f065cdgzs103", "10.9.11.154", 4000)
	if err != nil {
		logrus.Error(err.Error())
	}
	fmt.Println(c)
	for _, n := range c {
		fmt.Println(n.INSTANCE, n.TYPE, n.VERSION)
	}
}
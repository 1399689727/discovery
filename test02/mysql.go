package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/sirupsen/logrus"
	"log"
)


//mysql> show slave hosts;
//+-----------+--------------+------+-----------+--------------------------------------+
//| Server_id | Host         | Port | Master_id | Slave_UUID                           |
//+-----------+--------------+------+-----------+--------------------------------------+
//|     25179 | 172.30.65.68 | 3306 |     33316 | 77f4c49f-c8be-11ed-88da-002dac1e4144 |
//|     11332 | 172.30.65.69 | 3306 |     33316 | 795b7898-c8be-11ed-a03e-002dac1e4145 |
//+-----------+--------------+------+-----------+--------------------------------------+
//2 rows in set (0.00 sec)
// 注意：需要想办法排除 canal等用户；

//mysql> show slave hosts;
//+------------+--------------+-------+-----------+--------------------------------------+
//| Server_id  | Host         | Port  | Master_id | Slave_UUID                           |
//+------------+--------------+-------+-----------+--------------------------------------+
//| 1209872671 | 172.29.49.31 | 43318 |     25613 | 12cfa55c-c715-11ed-9521-78ac4430a7da |
//|      27772 | 10.9.10.7    |  3306 |     25613 | 4d38a8ab-9cc7-11ed-bf2c-78ac4453a2ca |
//|      67578 | 10.9.10.8    |  3306 |     25613 | df2e04ec-4461-11ec-a112-78ac4454e330 |
//|      56226 | 10.9.10.101  |  3306 |     25613 | e8fd12ee-4463-11ec-9efb-e4434bef3aca |
//| 1210003771 | 172.31.49.59 | 43460 |     25613 | 1d7676d9-c715-11ed-9521-78ac4430a7da |

type Node struct {
	Server_id    int
	Host 		 string
	Port  		 int
	Master_id    int
	Role         string
	Slave_UUID   string
}

func GetMyCluster(user string, pass string, ip string, port int) (map[int]*Node, error) {

	cluster := map[int]*Node{}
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
	sql := fmt.Sprintf("show slave hosts")
	fmt.Println(sql)

	rows, err := db.Query(sql)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}
	master := Node{}
	for rows.Next() {

		s := Node{}
		if err := rows.Scan(&s.Server_id, &s.Host, &s.Port, &s.Master_id, &s.Slave_UUID); err != nil {
			log.Fatal(err)
			return nil, err
		}
		s.Role = "slave"
		master.Master_id = s.Master_id
		//fmt.Println(s)
		cluster[s.Server_id] = &s
	}
	master.Host = ip
	master.Port = port
	master.Role = "master"
	cluster[master.Master_id] = &master
	return cluster, nil
}

func main () {
	// 172.28.88.14:3306
	// 172.30.65.67", 3306
	c, err := GetMyCluster("dba", "a0d196ebf12968f065cdgzs103", "172.30.65.67", 3306)
	if err != nil {
		logrus.Error(err.Error())
	}
	fmt.Println(c)
	for _, n := range c {
		fmt.Println(n.Host, n.Port, n.Role)
	}
}
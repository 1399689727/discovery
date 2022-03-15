package n9e



import (
	"encoding/json"
	"net/http"
	"io/ioutil"
	"fmt"
	"git.tigerbrokers.net/sunlong/discovery/pkg/logging"
	"git.tigerbrokers.net/sunlong/discovery/pkg/setting"
)

type LeafResult struct {

	Dat  LeafDat   `json:"dat"`
	Err  interface{}   `json:"err"`
}

type LeafDat struct {

	List  []Leaf  `json:"list"`
	Total int    `json:"total"`
}

type Leaf struct {

	ID 		int 		`json:"id"`
	UUID string 		`json:"uuid"`
	IDENT interface{} 	`json:"ident"`
	NAME interface{} 	`json:"name"`
	LABELS interface{} 	`json:"labels"`
	NOTE string 		`json:"note"`
	EXTEND string 		`json:"extend"`
	CATE string 		`json:"cate"`
	TENANT string 		`json:"tenant"`
	LAST_UPDATED string `json:"last_updated"`

}


func (server *Server)GetLeafId() error {

	// 	// Request URL: https://n9e-cn.tigerbrokers.net/api/rdb/node/1/resources?limit=10&p=1&query=172.30.65.36
	full_url := server.PrefixURL +  fmt.Sprintf("/api/rdb/node/1/resources?limit=10&p=1&query=%s", setting.AppSetting.IP)
	logging.Info("full_url:", full_url)

	//var result Result

	request, err := http.NewRequest("GET", full_url, nil)

	if err != nil {
		logging.Error(err.Error())
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Token", server.Token)


	client := http.Client{}
	resp, err := client.Do(request)
	defer resp.Body.Close()
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	//fmt.Println("Body:", resp.Body, "Status:",  resp.Status)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logging.Error(err.Error())
		return err
	}

	result := LeafResult{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		logging.Error(err.Error())
		return err
	}
	//fmt.Println("result:", result)
	if result.Dat.Total == 0 {
		server.node.ID = 0
		fmt.Println("add new node in n9e:", server.node.ID)
		logging.Info("add new node in n9e:", server.node.ID)
	} else {
		server.node.ID = result.Dat.List[0].ID
		logging.Info("server.id:", server.node.ID)
	}

	return nil
}


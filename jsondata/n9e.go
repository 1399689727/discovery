package jsondata


type Result struct {

	dat  Dat     `json:"dat"`
	err  error   `json:"err"`
}

type Dat struct {

	list  []Branch `json:"list"`
	total int      `json:"int"`
}

type Branch struct {

	ID 		int `json:"id"`
	UUID string `json:"uuid"`

}

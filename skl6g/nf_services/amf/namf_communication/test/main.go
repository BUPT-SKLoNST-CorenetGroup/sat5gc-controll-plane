package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type SmContextCreateData struct {
	Supi string `json:"supi,omitempty"`

	PduSessionId int32 `json:"pduSessionId,omitempty"`

	RequestType string `json:"requestType,omitempty"`
}

func main() {
	//fmt.Println("123")
	//smfIp := ""
	smContextCreateData := SmContextCreateData{
		Supi:         "123456",
		PduSessionId: 555,
		RequestType:  "INITIAL_REQUEST",
	}
	smContextCreateDataJson, _ := json.Marshal(smContextCreateData)
	reader := bytes.NewReader(smContextCreateDataJson)
	resp, _ := http.Post("http://10.128.193.202:8084/sm-contexts",
		"application/json;charset=utf-8",
		reader)
	defer resp.Body.Close()
	result, _ := ioutil.ReadAll(resp.Body)
	fmt.Println(string(result))
}

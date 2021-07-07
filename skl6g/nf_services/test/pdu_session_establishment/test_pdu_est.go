package main

import (
	"../../../config"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main(){
	Address := fmt.Sprintf("http://%s:%s/ue/NasMessage",config.Ip,config.UePort)
	fmt.Println(Address)
	resp, err := http.Post(Address,
		"application/json;charset=utf-8",
		strings.NewReader("name=cjb"))
	if err != nil{
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		// handle error
	}
	fmt.Println(string(body))
}


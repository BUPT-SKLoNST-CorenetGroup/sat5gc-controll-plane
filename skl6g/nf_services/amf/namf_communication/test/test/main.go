package main

import (
	"crypto/tls"
	"fmt"
	"io/ioutil"
	"net/http"
)

type person struct {
	Name string `json:"name"`
}

//发送http2报文
func main() {

	//如果需要测试自签名的证书 这里需要设置跳过证书检测 否则编译报错
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	client := &http.Client{Transport: tr}
	ServiceAddress := "https://127.0.0.1:8888/test"
	//p := person{"zhang"}
	//pJson,_ := json.Marshal(p)
	//reader := bytes.NewReader(pJson)
	//resp,_ := client.Post(ServiceAddress,
	//	"application/json;charset=utf-8",
	//	reader)
	resp, _ := client.Get(ServiceAddress)
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Println(string(body))
}

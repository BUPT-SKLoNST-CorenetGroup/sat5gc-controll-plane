package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
)

func main() {
	var rsp io.Reader
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}} //如果需要测试自签名的证书 这里需要设置跳过证书检测 否则编译报错
	client := &http.Client{Transport: tr}
	data := "cmd=123"
	resp, err := client.Post("https://127.0.0.1:8082/amf/123/N2Message", data, rsp)
	if err != nil {
		fmt.Println("err:", err)
	} else {
		defer resp.Body.Close()
		body, er := ioutil.ReadAll(resp.Body)
		if er != nil {
			fmt.Println("err:", er)
		} else {
			fmt.Println(string(body))
		}
	}

	//messgae,_ := json.Marshal("123")
	//reader := bytes.NewReader(messgae)
	//resp,err := http.Post("https://127.0.0.1:8082/amf/123/N2Message",
	//	"application/json;charset=utf-8",
	//	reader)
	//if err != nil{
	//	fmt.Println("err",err)
	//	return
	//}
	//defer resp.Body.Close()
	//result,_ := ioutil.ReadAll(resp.Body)
	//fmt.Println(string(result))
}

package handler

import (
	"crypto/tls"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
)

//gnb不做任何处理，直接转发收到的UE的NasMessage
func HandleNasMessage(c echo.Context) error {
	ueContextId := c.Param("ueContextId")
	c.String(http.StatusOK, "Gnb accept NasMessage succeed")
	//如果需要测试自签名的证书 这里需要设置跳过证书检测 否则编译报错
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
			//Certificates:
		},
	}
	client := &http.Client{Transport: tr}
	amfAddress := fmt.Sprintf("https://%s:%s/amf/%s/NasMessage", config2.Ip, config2.NewAmf, ueContextId)
	resp, err := client.Post(amfAddress,
		"application/json;charset=utf-8",
		c.Request().Body)
	if err != nil {
		fmt.Println("AMF accept NasMessage failed", err)
		return err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("ioutil error", err)
		return err
	}
	fmt.Println(string(body))
	return nil
}

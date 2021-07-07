/*
@TS23.502 4.2.2.2.2
@UE注册
@1.Registration Request
*/
package procedures

import (
	"bytes"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	"source/src/skl6g/config"
	"source/src/skl6g/nf_services/ue/handler"
)

func SendAnMessage(c echo.Context) error {
	AnMessage, err := handler.GetAnMessageJson()
	if err != nil {
		fmt.Println("GetAnMessageJson err", err)
		return err
	}
	reader := bytes.NewReader(AnMessage)
	GnbAddress := fmt.Sprintf("http://%s:%s/gnb/%s/AnMessage", config.Ip, config.GnbPort, handler.UeInfo.G5GUTI)
	resp, err := http.Post(GnbAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil {
		fmt.Println("ue post error", err)
		return c.String(http.StatusInternalServerError, "http post err")
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("ioutil error", err)
		return err
	}
	fmt.Println("Ue send AnMessage succeed")
	fmt.Println(string(body))
	return c.String(http.StatusOK, "Send AnMessage succeed")
}

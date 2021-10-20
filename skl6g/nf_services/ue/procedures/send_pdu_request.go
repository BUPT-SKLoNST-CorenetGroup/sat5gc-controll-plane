package procedures

import (
	"bytes"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	handler2 "source/skl6g/nf_services/ue/handler"
)

func SendNasMessage(c echo.Context) error {
	NasMessage, err := handler2.GetNasMessageJson()
	if err != nil {
		fmt.Println("GetNasMessageJson err", err)
		return err
	}
	reader := bytes.NewReader(NasMessage)
	GnbAddress := fmt.Sprintf("http://%s:%s/gnb/%s/NasMessage", config2.Ip, config2.GnbPort, handler2.UeInfo.G5GUTI)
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
	fmt.Println("Ue send NasMessage succeed")
	fmt.Println(string(body))
	return c.String(http.StatusOK, "Send NasMessage succeed")
}

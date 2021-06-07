package handler

import (
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	"../../config"
)

//gnb不做任何处理，直接转发收到的UE的NasMessage
func HandleNasMessage(c echo.Context)error{
	ueContextId := c.Param("ueContextId")
	c.String(http.StatusOK,"Gnb accept NasMessage succeed")
	amfAddress := fmt.Sprintf("http://%s:%s/amf/%s/NasMessage",config.Ip,config.NewAmf,ueContextId)
	resp,err := http.Post(amfAddress,
		"application/json;charset=utf-8",
		c.Request().Body)
	if err != nil{
		fmt.Println("AMF accept NasMessage failed",err)
		return err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("ioutil error",err)
		return err
	}
	fmt.Println(string(body))
	return nil
}
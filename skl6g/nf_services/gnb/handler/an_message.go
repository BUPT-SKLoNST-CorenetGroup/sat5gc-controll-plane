package handler

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	models2 "source/skl6g/nf_services/amf/models"
)

//对应TS23.502 4.2.2.2.2 step2,3
func HandleAnMessage(c echo.Context) error {
	AnMessage, err := TransferAnMessage(c)
	ueContextId := c.Param("ueContextId")
	if err != nil {
		return c.String(http.StatusInternalServerError, "Gnb accept AnMessage failed")
	}
	err = c.String(http.StatusOK, "Gnb accept AnMessage succeed")
	//
	AmfAddress := AMFSelection()
	fmt.Printf("Selected AMF address is %s\n", AmfAddress)
	N2Message := TransferAnMessageToN2Message(AnMessage)
	SendN2Message(N2Message, AmfAddress, ueContextId)
	return err
}

//把AnMessage Json转化为models.AnMessage结构体
func TransferAnMessage(c echo.Context) (*models2.AnMessage, error) {
	var AnMessage models2.AnMessage
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil.ReadAll err:", err)
		return nil, err
	}
	err = json.Unmarshal(result, &AnMessage)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
		return nil, err
	}
	return &AnMessage, nil
}

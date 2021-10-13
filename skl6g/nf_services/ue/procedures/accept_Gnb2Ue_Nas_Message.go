package procedures

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	models2 "source/skl6g/nf_services/amf/models"
)

func AcceptGnb2UeNasMessage(c echo.Context) error {
	var N2PduSessionRequest models2.N2PduSessionRequest
	// 从request中取body
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil.ReadAll err:", err)
		return c.String(http.StatusInternalServerError, "Ue accept Gnb2UeNasMessage failed")
	}
	//以json格式解码
	err = json.Unmarshal(result, &N2PduSessionRequest)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
		return c.String(http.StatusInternalServerError, "Ue accept Gnb2UeNasMessage failed")
	}
	c.String(http.StatusInternalServerError, "Ue accept Gnb2UeNasMessage succeed")
	/*-----------------------------------主逻辑-----------------------------------*/
	//TODO 处理PDU Session Establishment Accept
	fmt.Println("N2PduSessionRequest:", string(result))
	return nil
}

package handler
/*
*路由注册
*/
import (
	"../../../../../../vendor/github.com/labstack/echo"
	"fmt"
)

func NewRouter(c *echo.Group){
	c.POST("/amf/:ueContextId/N2Message",HandleN2Message)
	c.POST("/amf/:ueContextId/NasMessage",HandleNasMessage)
	c.POST("/amf/:smContextId/SMContextRes",HandleSmContextCreatedData)
	c.POST("/amf/:ueContextId/UpdateSMContext",HandleUpdateSMContext)
	fmt.Println("AMF customized router registration succeed")
}
package handler
/*
*路由注册
*/
import (
	"fmt"
	"github.com/labstack/echo"
)

func NewRouter(c *echo.Group){
	c.POST("/amf/:ueContextId/N2Message",HandleN2Message)
	c.POST("/amf/:ueContextId/NasMessage",HandleNasMessage)
	fmt.Println("AMF customized router registration succeed")
}
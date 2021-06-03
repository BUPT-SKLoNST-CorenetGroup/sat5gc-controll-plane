package handler
/*
*路由注册
*/
import (
	"fmt"
	"github.com/labstack/echo"
)

func NewRouter(c *echo.Group){
	c.POST("/amf/N2Message",HandleN2Message)
	fmt.Println("AMF customized router registration succeed")
}
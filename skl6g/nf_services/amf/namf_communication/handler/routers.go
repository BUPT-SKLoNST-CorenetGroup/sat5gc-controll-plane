package handler

/*
*路由注册
 */
import (
	"github.com/labstack/echo"
)

func NewRouter(c *echo.Group) {
	c.POST("/amf/:ueContextId/N2Message", HandleN2Message)
	c.POST("/amf/:ueContextId/NasMessage", HandleNasMessage)
	c.POST("/amf/:ueContextId/SMContextRes", HandleSmContextCreatedData)
	c.POST("/amf/:ueContextId/UpdateSMContext", HandleUpdatedSMContext)
	Logger.Info("[AMF]Customized Function Routers Registration")
}

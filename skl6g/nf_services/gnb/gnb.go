package gnb

import (
	"github.com/labstack/echo"
	"./handler"
	"../config"
)


func main(){
	c := echo.New()
	handler.NewRouter(*c.Group(""))//注册路由
	GnbAddress := config.Ip+":"+config.GnbPort
	c.Start(GnbAddress)
}
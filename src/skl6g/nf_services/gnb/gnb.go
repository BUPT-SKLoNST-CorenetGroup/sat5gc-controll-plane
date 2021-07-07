package main

import (
	"fmt"
	"github.com/labstack/echo"
	"source/src/skl6g/config"
	"source/src/skl6g/nf_services/gnb/handler"
)

func main() {
	e := echo.New()
	handler.NewRouter(*e.Group("")) //注册路由
	GnbAddress := config.Ip + ":" + config.GnbPort
	fmt.Printf("Gnb server address:%s\n", GnbAddress)
	e.Start(GnbAddress)
}

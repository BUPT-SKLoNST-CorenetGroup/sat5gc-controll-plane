package main

import (
	"fmt"
	"github.com/labstack/echo"
	config2 "source/skl6g/config"
	handler2 "source/skl6g/nf_services/gnb/handler"
)

func main() {
	e := echo.New()
	handler2.NewRouter(*e.Group("")) //注册路由
	GnbAddress := config2.Ip + ":" + config2.GnbPort
	fmt.Printf("Gnb server address:%s\n", GnbAddress)
	e.Start(GnbAddress)
}

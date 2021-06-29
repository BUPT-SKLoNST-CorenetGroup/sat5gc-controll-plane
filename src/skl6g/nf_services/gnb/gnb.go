package main

import (
	"../../config"
	"./handler"
	"fmt"
	"github.com/labstack/echo"
)


func main(){
	e := echo.New()
	handler.NewRouter(*e.Group(""))//注册路由
	GnbAddress := config.Ip+":"+config.GnbPort
	fmt.Printf("Gnb server address:%s\n",GnbAddress)
	e.Start(GnbAddress)
}
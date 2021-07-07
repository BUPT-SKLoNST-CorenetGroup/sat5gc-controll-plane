package main

import (
	"../../../../vendor/github.com/labstack/echo"
	"../../config"
	"./handler"
	"fmt"
)


func main(){
	e := echo.New()
	handler.NewRouter(*e.Group(""))//注册路由
	GnbAddress := config.Ip+":"+config.GnbPort
	fmt.Printf("Gnb server address:%s\n",GnbAddress)
	e.Start(GnbAddress)
}
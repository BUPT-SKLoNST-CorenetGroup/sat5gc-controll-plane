package main

import (
	"fmt"
	"github.com/labstack/echo"
	"./procedures"
	"../config"
)

func main(){
	e := echo.New()
	procedures.NewRouter(e.Group(""))
	UeAddress := fmt.Sprintf("%s:%s",config.Ip,config.UePort)
	fmt.Println(UeAddress)
	e.Start(UeAddress)
}
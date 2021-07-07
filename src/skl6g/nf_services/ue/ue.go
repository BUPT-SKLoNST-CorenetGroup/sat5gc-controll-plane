package main

import (
	"fmt"
	"github.com/labstack/echo"
	"source/src/skl6g/config"
	"source/src/skl6g/nf_services/ue/procedures"
)

func main() {
	e := echo.New()
	procedures.NewRouter(e.Group(""))
	UeAddress := fmt.Sprintf("%s:%s", config.Ip, config.UePort)
	fmt.Printf("UE server address:%s\n", UeAddress)
	e.Start(UeAddress)
}

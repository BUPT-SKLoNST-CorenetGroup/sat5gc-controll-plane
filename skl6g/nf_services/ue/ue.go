package main

import (
	"fmt"
	"github.com/labstack/echo"
	config2 "source/skl6g/config"
	procedures2 "source/skl6g/nf_services/ue/procedures"
)

func main() {
	e := echo.New()
	procedures2.NewRouter(e.Group(""))
	UeAddress := fmt.Sprintf("%s:%s", config2.Ip, config2.UePort)
	fmt.Printf("UE server address:%s\n", UeAddress)
	e.Start(UeAddress)
}

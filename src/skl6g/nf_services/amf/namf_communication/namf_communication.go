package main

import (
	"../../../../../vendor/github.com/labstack/echo"
	"./handler"
	"./services"
	"fmt"
	"os"
)

func main(){
	//参数中写明port
	port := os.Args[1]
	e := echo.New()
	//注册标准接口服务
	communication.NewRouter(e.Group(""))
	//注册自定义服务
	handler.Init(e.Group(""),port)
	//启动http server, 并监听8080端口，冒号（:）前面为空的意思就是绑定网卡所有Ip地址，本机支持的所有ip地址都可以访问
	AMFAddress := ""+":"+port
	fmt.Printf("AMF server address:%s\n",AMFAddress)
	certFilePath := "./auth/cert.pem"
	ketFilePath := "./auth/key.pem"
	e.StartTLS(AMFAddress,certFilePath,ketFilePath)
}
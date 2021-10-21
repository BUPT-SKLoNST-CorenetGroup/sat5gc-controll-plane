package main

import (
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"os"
	config2 "source/skl6g/config"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	communication2 "source/skl6g/nf_services/amf/namf_communication/services"
	ngap2 "source/skl6g/utils/ngap"
	service2 "source/skl6g/utils/ngap/service"
)

func main() {
	//参数中写明port
	amfPort := os.Args[1]
	e := echo.New()

	//AMF初始化
	handler2.Init(e.Group(""), amfPort)
	//注册标准接口服务
	communication2.NewRouter(e.Group(""))
	//启动http server, 并监听8080端口，冒号（:）前面为空的意思就是绑定网卡所有Ip地址，本机支持的所有ip地址都可以访问
	amfIP := ""
	AMFAddress := amfIP + ":" + amfPort
	handler2.Logger.Info("[AMF]Bind IP Address",
		zap.String("ip", amfIP),
		zap.String("port", amfPort),
	)
	certFilePath := "./auth/cert.pem"
	ketFilePath := "./auth/key.pem"
	//go e.StartTLS(AMFAddress, certFilePath, ketFilePath)
	go e.StartTLS(AMFAddress, certFilePath, ketFilePath)
	//启动ngap server
	service2.Run(config2.NgapIPList, 38412, ngap2.Dispatch)
}

package main

import (
	"../../../nf_services/smf/nsmf_pdusession/services"
	"github.com/labstack/echo"
<<<<<<< HEAD:skl6g/nf_services/smf/nsmf_pdusession/nsmf_pdusession.go
	"github.com/labstack/echo/middleware"
	"net/http"
	"os"
	"source"
	"skl6g/logs"
	"skl6g/nf_services/smf/nsmf_pdusession/services"
	"strconv"
=======
>>>>>>> 3453758e654a29a69afc344bff0caad743aefd56:src/skl6g/nf_services/smf/nsmf_pdusession/nsmf_pdusession.go
)

func main(){

	e := echo.New()
	e.POST("/sm-contexts", services.PostSmContexts)
	services.Init()

	services.ServicesRouterRegistration(e.Group(""))
	e.Start(":8084")
	//e.GET("/request", func(c echo.Context) error {
	//	req := c.Request()
	//	format := `
	//		<code>
	//			Protocol: %s<br>
	//			Host: %s<br>
	//			Remote Address: %s<br>
	//			Method: %s<br>
	//			Path: %s<br>
	//		</code>
	//	`
	//services.ServicesRouterRegistration(e.Group(""))
//	return c.HTML(http.StatusOK, fmt.Sprintf(format, req.Proto, req.Host, req.RemoteAddr, req.Method, req.URL.Path))
	//})

	//e.POST("./request", services.PostPDUSession)

	//http2
	//s := &http2.Server{
	//	MaxConcurrentStreams: 250,
	//	MaxReadFrameSize:     1048576,
	//	IdleTimeout:          10 * time.Second,
	//}

	//e.Use(middleware.Recover())
	//// echo自身的日志，可以用于详细消息回显，与项目的日志不直接关联
	//e.Use(middleware.Logger())

	//http2启动
	//e.Logger.Fatal(e.StartH2CServer(":20777", s))

	//e.Logger.Fatal(e.StartTLS(":20777", "E:\\Project\\SKL6G\\src\\skl6g\\nf_services\\amf\\namf_communication\\auth\\cert.pem",
	//	"E:\\Project\\SKL6G\\src\\skl6g\\nf_services\\amf\\namf_communication\\auth\\key.pem"))
}
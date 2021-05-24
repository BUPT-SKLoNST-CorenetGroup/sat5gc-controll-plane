package main

import (
	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	"golang.org/x/net/http2"
	"skl6g/config/cfginstance"
	"skl6g/logs"
	"skl6g/nf_services/smf/nsmf_pdusession/services"
	"time"
)

func main(){

	e := echo.New()

	//e.GET(string(config.Nsmf_PDUSession), func(c echo.Context) error {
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
	//	return c.HTML(http.StatusOK, fmt.Sprintf(format, req.Proto, req.Host, req.RemoteAddr, req.Method, req.URL.Path))
	//})

	e.POST(string(config.Nsmf_PDUSession), services.PostPDUSession)


	s := &http2.Server{
		MaxConcurrentStreams: 250,
		MaxReadFrameSize:     1048576,
		IdleTimeout:          10 * time.Second,
	}

	logs.InitCommonLogger()
	e.Use(middleware.Recover())
	// echo自身的日志，可以用于详细消息回显，与项目的日志不直接关联
	e.Use(middleware.Logger())

	e.Logger.Fatal(e.StartH2CServer(":20777", s))
	//e.Logger.Fatal(e.StartTLS(":20777", "E:\\Project\\SKL6G\\src\\skl6g\\nf_services\\amf\\namf_communication\\auth\\cert.pem",
	//	"E:\\Project\\SKL6G\\src\\skl6g\\nf_services\\amf\\namf_communication\\auth\\key.pem"))
}
package main

import (
	"bufio"
	"fmt"
	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	"net/http"
	"os"
	"skl6g/config/cfginstance"
	"skl6g/logs"
	"skl6g/nf_services/smf/nsmf_pdusession/services"
	"strconv"
)

func main(){

	e := echo.New()

	e.GET("/request", func(c echo.Context) error {
		req := c.Request()
		format := `
			<code>
				Protocol: %s<br>
				Host: %s<br>
				Remote Address: %s<br>
				Method: %s<br>
				Path: %s<br>
			</code>
		`
		return c.HTML(http.StatusOK, fmt.Sprintf(format, req.Proto, req.Host, req.RemoteAddr, req.Method, req.URL.Path))
	})

	e.POST(string(config.Nsmf_PDUSession), services.PostPDUSession)


	//s := &http2.Server{
	//	MaxConcurrentStreams: 250,
	//	MaxReadFrameSize:     1048576,
	//	IdleTimeout:          10 * time.Second,
	//}

	logs.InitCommonLogger()
	e.Use(middleware.Recover())
	// echo自身的日志，可以用于详细消息回显，与项目的日志不直接关联
	fd, _ := os.OpenFile("./src/skl6g/logs/echo.log", os.O_CREATE|os.O_APPEND|os.O_RDWR, 0660)
	//e.Logger.SetOutput(bufio.NewWriter(fd))

	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "method=${method}, uri=${uri}, status=${status}\n",
		Output: bufio.NewWriter(fd),
	}))

	cfgFinal := config.SmfConfigInit("./src/skl6g/config/cfgfile/nsmf_pdusession_cfg.yaml")
	//e.Logger.Fatal(e.StartH2CServer(":20777", s))
	//e.Logger.Fatal(e.StartTLS(":20777", config.Nsmf_pdusession_cert, config.Nsmf_pdusession_key))
	e.Logger.Fatal(e.StartTLS(cfgFinal.Cfg.Deploy.Addr + ":" + strconv.Itoa(cfgFinal.Cfg.Deploy.Port), config.Nsmf_pdusession_cert, config.Nsmf_pdusession_key))
}
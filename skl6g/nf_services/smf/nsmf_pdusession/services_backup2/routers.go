package services

import (
	"fmt"
	"github.com/labstack/echo"
	"net/http"
)

type Route struct {
	Name        string
	Method      string
	Pattern     string
	HandlerFunc echo.HandlerFunc
}

type Routes []Route

func HandleIndex(c echo.Context) error {
	return c.String(http.StatusOK, "hello,smf!")
}

//服务注册
func ServicesRouterRegistration(e *echo.Group) {
	rpath := "/"
	for _, r := range routes {
		switch r.Method {
		case "GET":
			e.GET(rpath+r.Pattern, r.HandlerFunc)
		case "POST":
			e.POST(rpath+r.Pattern, r.HandlerFunc)
		case "PUT":
			e.PUT(rpath+r.Pattern, r.HandlerFunc)
		case "DELETE":
			e.DELETE(rpath+r.Pattern, r.HandlerFunc)
		}
	}
	fmt.Println("sucess!")
}

var routes = Routes{
	//{
	//	"PostSMContext",
	//	strings.ToUpper("Post"),
	//	"/sm-contexts",
	//	PostSmContexts,
	//},
}

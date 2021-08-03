package main

import (
	"fmt"
	"net/http"
	//导入echo包
	"github.com/labstack/echo"
)

func saveUser(c echo.Context) error {
	// 方式1：获取url上的path参数，url模式里面定义了参数:id
	//id := c.Param("username")

	//方式2：获取query参数，例如：/users?username=tizi365&type=2
	username := c.QueryParam("username") //值为："tizi365"
	//usertype := c.QueryParam("type")      //值为："2"
	fmt.Println(username)
	return c.String(http.StatusOK, "123")
}
func inithandle(e *echo.Group) {
	e.GET("/hello1/:id", func(c echo.Context) error {
		return c.String(http.StatusNotFound, c.Param("id"))
	})
}
func main() {
	//实例化echo对象。
	e := echo.New()
	inithandle(e.Group(""))
	//注册一个Get请求, 路由地址为: /hello  并且绑定一个控制器函数, 这里使用的是闭包函数。
	e.GET("/hello", func(c echo.Context) error {
		//控制器函数直接返回一个字符串，http响应状态为http.StatusOK，就是200状态。
		return c.String(http.StatusNotFound, "hello echo")
	})
	e.POST("/users", saveUser)
	//启动http server, 并监听8080端口，冒号（:）前面为空的意思就是绑定网卡所有Ip地址，本机支持的所有ip地址都可以访问。
	e.Start(":8080")
}

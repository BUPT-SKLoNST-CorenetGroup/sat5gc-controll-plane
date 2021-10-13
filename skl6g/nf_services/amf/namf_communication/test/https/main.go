package main

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"time"
)

type person struct {
	Name string `json:"name"`
}

func handle(c echo.Context) error {
	fmt.Println("get message")
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil readall err", err)
		return err
	}
	var p person
	err = json.Unmarshal(result, &p)
	if err != nil {
		fmt.Println("json unmarshal err", err)
		return err
	}
	fmt.Println(string(result))
	fmt.Println(p)
	t := time.Now()
	time := fmt.Sprintf("%d:%d:%d", t.Hour(), t.Minute(), t.Second())
	c.String(200, "Got that "+time)
	return nil
}
func main() {
	e := echo.New()
	e.POST("/test", handle)
	e.GET("/test", handle)
	//cerPath := "server.crt"
	//keyPath := "server.key"
	cerPath := "../../auth/cert.pem"
	keyPath := "../../auth/key.pem"
	e.StartTLS(":8888", cerPath, keyPath)
}

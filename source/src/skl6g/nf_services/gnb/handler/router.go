package handler

import (
	"fmt"
	"github.com/labstack/echo"
)

func NewRouter(c echo.Group){
	c.POST("/gnb/AnMessage",HandleAnMessage)
	fmt.Println("Gnb router registration succeeded")
}
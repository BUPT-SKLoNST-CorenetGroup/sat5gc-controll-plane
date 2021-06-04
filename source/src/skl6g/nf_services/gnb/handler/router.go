package handler

import (
	"fmt"
	"github.com/labstack/echo"
)

func NewRouter(c echo.Group){
	c.POST("/gnb/AnMessage",HandleAnMessage)
	c.POST("/gnb/RegistrationAccept",HandleRegistrationAccept)
	fmt.Println("Gnb router registration succeeded")
}
package handler

import (
	"fmt"
	"github.com/labstack/echo"
)

func NewRouter(c echo.Group){
	c.POST("/gnb/:ueContextId/AnMessage",HandleAnMessage)
	c.POST("/gnb/RegistrationAccept",HandleRegistrationAccept)
	c.POST("/gnb/:ueContextId/NasMessage",HandleNasMessage)
	fmt.Println("Gnb router registration succeeded")
}
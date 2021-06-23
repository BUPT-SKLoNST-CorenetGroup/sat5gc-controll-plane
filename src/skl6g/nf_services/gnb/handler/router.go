package handler

import (
	"../../../../../vendor/github.com/labstack/echo"
	"fmt"
)

func NewRouter(c echo.Group){
	c.POST("/gnb/:ueContextId/AnMessage",HandleAnMessage)
	c.POST("/gnb/RegistrationAccept",HandleRegistrationAccept)
	c.POST("/gnb/:ueContextId/NasMessage",HandleNasMessage)
	c.POST("/gnb/:ueContextId/N2PduSessionRequest",HandleN2PduSessionRequest)
	fmt.Println("Gnb router registration succeeded")
}
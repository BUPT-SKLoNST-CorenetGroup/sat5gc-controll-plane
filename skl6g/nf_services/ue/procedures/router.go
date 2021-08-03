package procedures

import (
	"fmt"
	"github.com/labstack/echo"
)

func NewRouter(e *echo.Group) {
	e.POST("/ue/RegistrationRequest", SendAnMessage)
	e.POST("/ue/RegistrationAccept", AcceptRegistrationAccept)
	e.POST("/ue/NasMessage", SendNasMessage)
	e.POST("/ue/Gnb2UeNasMessage", AcceptGnb2UeNasMessage)
	fmt.Println("Ue new router succeed")
}

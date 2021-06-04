package procedures

import (
	"fmt"
	"github.com/labstack/echo"
)

func NewRouter(e *echo.Group){
	e.POST("/ue/RegistrationRequest",SendAnMessage)
	e.POST("/ue/RegistrationAccept",AcceptRegistrationAccept)
	fmt.Println("Ue new router succeed")
}

package procedures

import (
	"fmt"
	"github.com/labstack/echo"
)

func NewRouter(e *echo.Group){
	e.POST("/ue/registration_request",SendAnMessage)
	fmt.Println("Ue new router succeed")
}

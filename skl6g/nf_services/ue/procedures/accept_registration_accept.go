package procedures

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	models2 "source/skl6g/nf_services/amf/models"
)

func AcceptRegistrationAccept(c echo.Context) error {
	req, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil readall err", err)
		return c.String(http.StatusNotFound, "UE accept registration accept failed")
	}

	var registrationAccept models2.RegistrationAccept
	err = json.Unmarshal(req, &registrationAccept)
	if err != nil {
		fmt.Println("json unmarshal err", err)
		return c.String(http.StatusNotFound, "Accept registration accept failed")
	}
	c.String(http.StatusOK, "UE accept registration accept succeed")
	fmt.Println("RegistrationAccept:", registrationAccept)
	if registrationAccept.G5_GUTINil == true {
		//UE对新的注册也使用已有注册分配的5G-GUTI
	}
	if registrationAccept.RegistrtionAreaNil == true {
		//UE应该认为旧的Registration Area有效
	}
	return nil
}

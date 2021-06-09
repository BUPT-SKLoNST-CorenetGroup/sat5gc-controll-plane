package handler

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	"../../../smf/models"
)

func HandleSMContextRes(c echo.Context)error{
	/*------------------------------解包------------------------------*/
	result,err := ioutil.ReadAll(c.Request().Body)
	if err != nil{
		fmt.Println("ioutil readall err",err)
		return c.String(http.StatusInternalServerError,"AMF accept SmContext failed")
	}
	smContextId := c.Param("smContextId")

	var smContextCreatedData  models.SmContextCreatedData
	err = json.Unmarshal(result,&smContextCreatedData)
	if err != nil{
		fmt.Println("json unmarshal err",err)
		return c.String(http.StatusInternalServerError,"AMF accept NasMessage failed")
	}
	c.String(http.StatusInternalServerError,"AMF accept NasMessage succeed")
	fmt.Println("Accept NasMessage succeed")
	fmt.Println("NasMessage:",smContextCreatedData)
	AMF.ListOfSmfId[smContextCreatedData.PduSessionId] = smContextId
}
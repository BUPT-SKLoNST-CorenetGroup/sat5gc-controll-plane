package handler
/*
*处理SmContextCreatedData
 */
import (
	"../../../smf/models"
	"encoding/json"
	"fmt"
	"../../../../../../vendor/github.com/labstack/echo"
	"io/ioutil"
	"net/http"
)

//customized
//处理SmContextCreatedData
func HandleSmContextCreatedData(c echo.Context)error{
	/*------------------------------解包------------------------------*/
	result,err := ioutil.ReadAll(c.Request().Body)
	if err != nil{
		fmt.Println("ioutil readall err",err)
		return c.String(http.StatusInternalServerError,"AMF accept smContextCreatedData failed")
	}
	smContextId := c.Param("smContextId")

	var smContextCreatedData  models.SmContextCreatedData
	err = json.Unmarshal(result,&smContextCreatedData)
	if err != nil{
		fmt.Println("json unmarshal err",err)
		return c.String(http.StatusInternalServerError,"AMF accept smContextCreatedData failed")
	}
	c.String(http.StatusOK,"AMF accept smContextCreatedData succeed")
	fmt.Println("Accept smContextCreatedData succeed")
	fmt.Println("smContextCreatedData:",string(result))
	//保存pdu session到smContextId的映射
	AMF.ListOfSmfId[smContextCreatedData.PduSessionId] = smContextId
	return nil
}
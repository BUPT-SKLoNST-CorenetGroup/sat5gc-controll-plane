package handler

/********************************
**             概要             **
**        Pdu会话建立step 5      **
*********************************/

/********************************************
**                  标准流程                 **
**              Pdu会话建立step 5            **
**  Pdu Session Create SM Context Response **
**                 SMF--->AMF              **
********************************************/

import (
	"../../../smf/models"
	"encoding/json"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
)

//HandleSmContextCreatedData customized
//功能:处理SmContextCreatedData
func HandleSmContextCreatedData(c echo.Context)error{
	var smContextCreatedData  models.SmContextCreatedData
	smContextId := c.Param("smContextId")
	/*------------------------------解包------------------------------*/
	result,err := ioutil.ReadAll(c.Request().Body)
	if err != nil{
		c.String(http.StatusInternalServerError,"AMF Accept SmContextCreatedData Failed")
		Logger.Fatal("[AMF]Io Util Read All Err",zap.Error(err))
	}
	if err = json.Unmarshal(result,&smContextCreatedData);err != nil{
		c.String(http.StatusInternalServerError,"AMF Accept SmContextCreatedData Failed")
		Logger.Fatal("[AMF]Json Unmarshal Err",zap.Error(err))
	}
	c.String(http.StatusOK,"AMF Accept SmContextCreatedData")
	Logger.Info("[AMF]Accept Pdu Session Establishment Create SM Context Response")
	//fmt.Println("smContextCreatedData:",string(result))

	//保存pdu session到smContextId的映射
	AMF.ListOfSmfId[smContextCreatedData.PduSessionId] = smContextId
	return nil
}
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
	"encoding/json"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	models2 "source/skl6g/nf_services/amf/models"
	models3 "source/skl6g/nf_services/smf/models"
)

//HandleSmContextCreatedData customized
//功能:处理SmContextCreatedData
func HandleSmContextCreatedData(c echo.Context) error {
	var smContextCreatedData models3.SmContextCreatedData
	ueContextId := c.Param("ueContextId")
	/*------------------------------解包------------------------------*/
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		c.String(http.StatusInternalServerError, "AMF Accept SmContextCreatedData Failed")
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}
	if err = json.Unmarshal(result, &smContextCreatedData); err != nil {
		c.String(http.StatusInternalServerError, "AMF Accept SmContextCreatedData Failed")
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
	}
	c.String(http.StatusOK, "AMF Accept SmContextCreatedData")
	Logger.Info("[AMF]Accept Pdu Session Establishment Create SM Context Response")
	//fmt.Println("smContextCreatedData:",string(result))

	//保存pdu session到smContextId的映射
	smContext := models2.SmContext{
		SmfID:             smContextCreatedData.SmContextId,
		SmfUri:            config2.SmfIp + ":" + config2.SmfPort,
		UserLocation:      models2.UserLocation{},
		PduSessionContext: &models2.PduSessionContext{},
	}
	AMFContext.Ue[ueContextId].SmContextList[smContextCreatedData.PduSessionId] = &smContext
	return nil
}

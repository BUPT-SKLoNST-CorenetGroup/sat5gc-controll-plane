package handler

/****************************
**           概要           **
**       处理NasMessage     **
****************************/

/****************************************
**                 标准流程              **
**              Pdu会话建立step1         **
**   Pdu Session Establishment Request **
**                RAN--->AMF           **
****************************************/

/********************************************
**                  标准流程                 **
**               Pdu会话建立step3            **
**   Pdu Session Create SM Context Request **
**                 AMF--->SMF              **
********************************************/

/********************************************
**                  标准流程                 **
**               Pdu会话建立step5            **
**  Pdu Session Create SM Context Response **
**                 SMF--->AMF              **
********************************************/
import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	models3 "source/skl6g/nf_services/amf/models"
	models2 "source/skl6g/nf_services/smf/models"
)

//HandleNasMessage customized
//功能:处理NasMessage
func HandleNasMessage(c echo.Context) error {
	var NasMessage models3.NasMessage
	var smContextCreatedData models2.SmContextCreatedData
	ueContextId := c.Param("ueContextId")

	/*------------------------------解包------------------------------*/
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		c.String(http.StatusInternalServerError, "AMF Accept NasMessage Failed")
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}

	if err = json.Unmarshal(result, &NasMessage); err != nil {
		c.String(http.StatusInternalServerError, "AMF Accept NasMessage Failed")
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
	}
	c.String(http.StatusInternalServerError, "AMF Accept NasMessage Succeed")
	Logger.Info("[AMF]Pdu Session Establishment Step 1:Accept Pdu Session Establishment Request")
	//fmt.Println("NasMessage:",NasMessage)
	/*------------------------------Pdu Session Establishment Step 1------------------------------*/
	amfUe := GetAMFUe(ueContextId, NasMessage.AccessType)
	if NasMessage.PduSessionType == models3.Initial_Request {
		//PDU Session ID未用于任何已存在的UE的Pdu Sessions中
		for _, y := range amfUe.SmContextList {
			if y.PduSessionContext.PduSessionId == NasMessage.PduSessionId {
				problemDetails := models3.ProblemDetails{
					Cause: "PDU Session ID Existed",
				}
				problemDetailsJson, err := json.Marshal(problemDetails)
				if err != nil {
					fmt.Println("json marshal err", err)
					return err
				}
				return c.JSON(http.StatusForbidden, problemDetailsJson)
			}
		}
	}
	//如果NAS message不包含S-NSSAI，则AMF从现有的Allowed NSSAI中确定一个Serving PLMN 的S-NSSAI给该UE
	if len(NasMessage.Snssai) == 0 {
		NasMessage.Snssai = append(NasMessage.Snssai, GetSnssai())
	}
	//Pdu session id与Snssai 对应关系添加到map中
	AMFContext.Ue[ueContextId].SmContextList[NasMessage.PduSessionId].PduSessionContext.SNssai = NasMessage.Snssai[0]
	//Pdu session id关联Pdu session access type
	AMFContext.Ue[ueContextId].SmContextList[NasMessage.PduSessionId].PduSessionContext.AccessType = NasMessage.AccessType
	/*------------------------------Pdu Session Establishment Step 3------------------------------*/
	smfAddress := SmfSelection()
	smContextCreateData := models2.SmContextCreateData{
		G5GUTI:       ueContextId,
		Supi:         amfUe.Supi,
		Pei:          amfUe.Pei,
		PduSessionId: NasMessage.PduSessionId,
		Dnn:          NasMessage.Dnn,
		SNssai:       models2.Snssai(NasMessage.Snssai[0]),
		RequestType:  models2.RequestType(models2.INITIAL_REQUEST),
	}
	smContextCreateDataJson, err := json.Marshal(smContextCreateData)
	if err != nil {
		Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
	}
	reader := bytes.NewReader(smContextCreateDataJson)
	resp, err := http.Post(smfAddress,
		"application/json;charset=utf-8",
		reader)
	Logger.Info("[AMF]Pdu Session Establishment Step 3:Send Pdu Session Create SM Context Request")

	/*------------------------------Pdu Session Establishment Step 5------------------------------*/
	if err != nil {
		Logger.Error("[AMF]Accept Pdu Session Create SM Context Response Failed")
		return err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}
	if err = json.Unmarshal(body, &smContextCreatedData); err != nil {
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
	}

	info := fmt.Sprintf("PduSessionId is %d,SmContextId is %s", smContextCreatedData.PduSessionId,
		smContextCreatedData.SmContextId)
	Logger.Info("[AMF]" + (string(body)) + info)
	//fmt.Println(string(body))
	//保存pdu session对应的smf id
	AMFContext.Ue[ueContextId].SmContextList[NasMessage.PduSessionId].SmfID = smContextCreatedData.SmContextId
	//fmt.Printf("PduSessionId is %d,SmContextId is %s\ntest succeed\n",smContextCreatedData.PduSessionId,
	//	smContextCreatedData.SmContextId)
	return nil
}

//SmfSelection customized
//功能:SMF选择
func SmfSelection() string {
	return fmt.Sprintf("http://%s:%s/sm-contexts", config2.SmfIp, config2.SmfPort)
}

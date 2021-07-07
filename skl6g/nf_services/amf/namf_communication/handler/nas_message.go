package handler
/*
*处理NasMessage
*/
import (
	"../../../../../../vendor/github.com/labstack/echo"
	"../../../../config"
	smodels "../../../smf/models"
	"../../models"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

//customized
//功能:处理NasMessage
func HandleNasMessage(c echo.Context)error{
	/*------------------------------解包------------------------------*/
	result,err := ioutil.ReadAll(c.Request().Body)
	if err != nil{
		fmt.Println("ioutil readall err",err)
		return c.String(http.StatusInternalServerError,"AMF accept NasMessage failed")
	}
	ueContextId := c.Param("ueContextId")
	var NasMessage  models.NasMessage
	err = json.Unmarshal(result,&NasMessage)
	if err != nil{
		fmt.Println("json unmarshal err",err)
		return c.String(http.StatusInternalServerError,"AMF accept NasMessage failed")
	}
	c.String(http.StatusInternalServerError,"AMF accept NasMessage succeed")
	fmt.Println("Accept NasMessage succeed")
	fmt.Println("NasMessage:",NasMessage)
	/*------------------------------主逻辑------------------------------*/
	ueContext := GetUEContext(ueContextId,NasMessage.AccessType)
	if NasMessage.PduSessionType == models.Initial_Request{
		//PDU Session ID未用于任何已存在的UE的Pdu Sessions中
		for _,y := range ueContext.SessionContextList{
			if y.PduSessionId == NasMessage.PduSessionId{
				problemDetails := models.ProblemDetails{
					Cause: "PDU Session ID Existed",
				}
				problemDetailsJson,err := json.Marshal(problemDetails)
				if err != nil{
					fmt.Println("json marshal err",err)
					return err
				}
				return c.JSON(http.StatusForbidden,problemDetailsJson)
			}
		}
	}
	//如果NAS message不包含S-NSSAI，则AMF从现有的Allowed NSSAI中确定一个Serving PLMN 的S-NSSAI给该UE
	if len(NasMessage.Snssai) == 0{
		NasMessage.Snssai = append(NasMessage.Snssai,GetSnssai())
	}
	//Pdu session id与Snssai 对应关系添加到map中
	AMF.ListOfPduSessionSnssai[NasMessage.PduSessionId] = &NasMessage.Snssai[0]
	//Pdu session id关联Pdu session access type
	AMF.ListOfPduAccessType[NasMessage.PduSessionId] = NasMessage.AccessType
	/*------------------------------给SMF发送 step3------------------------------*/
	smfAddress := SmfSelection()
	smContextCreateData := smodels.SmContextCreateData{
		G5GUTI:ueContextId,
		Supi: ueContext.Supi,
		Pei: ueContext.Pei,
		PduSessionId:NasMessage.PduSessionId,
		Dnn: NasMessage.Dnn,
		SNssai:smodels.Snssai(NasMessage.Snssai[0]),
		RequestType:smodels.RequestType(smodels.INITIAL_REQUEST),
	}
	smContextCreateDataJson,err := json.Marshal(smContextCreateData)
	if err != nil{
		fmt.Println("json marshal err",err)
		return err
	}
	reader := bytes.NewReader(smContextCreateDataJson)
	resp, err := http.Post(smfAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil{
		fmt.Println("AMF send NasMessage failed")
		return err
	}
	defer resp.Body.Close()
	body,err := ioutil.ReadAll(resp.Body)
	if err != nil{
		fmt.Println("ioutill readall err",err)
		return err
	}
	var smContextCreatedData smodels.SmContextCreatedData
	err = json.Unmarshal(body,&smContextCreatedData)
	if err != nil{
		fmt.Println("json unmarshal err",err)
		return err
	}
	fmt.Println(string(body))
	//保存pdu session对应的smf id
	AMF.ListOfSmfId[smContextCreatedData.PduSessionId] = smContextCreatedData.SmContextId
	fmt.Printf("PduSessionId is %d,SmContextId is %s\ntest succeed\n",smContextCreatedData.PduSessionId,
		smContextCreatedData.SmContextId)
	//a := io.ReadCloser()
	//c.Request().Body.Close()
	return nil
}

//customized
//功能:SMF选择
func SmfSelection()string{
	return fmt.Sprintf("http://%s:%s/sm-contexts",config.SmfIp,config.SmfPort)
}
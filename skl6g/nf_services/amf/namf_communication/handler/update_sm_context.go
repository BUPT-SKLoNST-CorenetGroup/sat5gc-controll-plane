package handler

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

//step 14——step 17
func HandleUpdateSMContext(c echo.Context)error{
	var n2PduSessionResponse models.N2PDUSessionResponse
	// 从request中取body
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil.ReadAll err:", err)
		return err
	}
	//以json格式解码
	err = json.Unmarshal(result, &n2PduSessionResponse)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
		return err
	}
	/*处理收到的n2PduSessionResponse*/
	//TODO 无
	/*step15*/
	var smContextUpdateData = smodels.SmContextUpdateData{
		RequestType: smodels.RequestType(smodels.INITIAL_REQUEST),
		N2SmInformation:n2PduSessionResponse.N2SmInformation,
	}
	result,err = json.Marshal(smContextUpdateData)
	if err != nil{
		fmt.Println("json marshal err",err)
		return nil
	}
	sender := bytes.NewReader(result)
	smfId := AMF.ListOfSmfId[n2PduSessionResponse.PduSessionId]
	smfAddress := fmt.Sprintf("http://%s:%s/sm-contexts/%s/modify",config.SmfIp,config.SmfPort,smfId)
	resp,err := http.Post(smfAddress,
		"application/json;charset=utf-8",
		sender)
	if err != nil{
		fmt.Println("Amf send N2PduSessionRequest err",err)
		return err
	}
	result,err = ioutil.ReadAll(resp.Body)
	if err != nil{
		fmt.Println("ioutil err",err)
		return err
	}

	/*step17——处理UpdateSMContext Response*/
	//TODO 无
	fmt.Println("UpdateSMContext Response:",string(result))
	return nil
}
package handler
/*
* pdu session establishment step 12 14 15
*/
import (
	"../../../config"
	"../../models"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

func N2PduSession(N1N2MessageTransferReqData models.N1N2MessageTransferReqData,ueContextId string){
	/*给RAN发送消息，对应step12*/
	var N2PduSessionRequest = models.N2PduSessionRequest {
		N2SmInformation : N1N2MessageTransferReqData.N2InfoContainer.SmInfo,
		N1MessageContainer: N1N2MessageTransferReqData.N1MessageContainer,
		PduSessionId: N1N2MessageTransferReqData.PduSessionId,
	}
	N2PduSessionRequestJson,err := json.Marshal(N2PduSessionRequest)
	if err != nil{
		fmt.Println("json marhsal err",err)
	}
	gnbAddress := fmt.Sprintf("http://%s:%s/gnb/%s/N2PduSessionRequest","127.0.0.1",config.GnbPort,ueContextId)
	reader := bytes.NewReader(N2PduSessionRequestJson)
	resp,err := http.Post(gnbAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil{
		fmt.Println("Amf send N2PduSessionRequest err",err)
	}
	result,err := ioutil.ReadAll(resp.Body)
	if err != nil{
		fmt.Println("ioutil err",err)
	}
	fmt.Println(string(result))
	/*未处理GNB的响应，直接至step15*/
	sender := bytes.NewReader(result)
	smfId := N1N2MessageTransferReqData.SmfId
	smfAddress := fmt.Sprintf("http://%s:%s/sm-contexts/%s/modify",config.Ip,config.SmfPort,smfId)
	resp,err = http.Post(smfAddress,
					"application/json;charset=utf-8",
					sender)
	if err != nil{
		fmt.Println("Amf send N2PduSessionRequest err",err)
	}
	result,err = ioutil.ReadAll(resp.Body)
	if err != nil{
		fmt.Println("ioutil err",err)
	}
	fmt.Println("UpdateSMContext Response:",string(result))

	/*step17——处理UpdateSMContext Response*/
	
}
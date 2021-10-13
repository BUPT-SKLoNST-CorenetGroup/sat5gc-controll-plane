package handler

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	models2 "source/skl6g/nf_services/amf/models"
)

func TransferAnMessageToN2Message(AnMessage *models2.AnMessage) models2.N2Message {
	var N2Message models2.N2Message
	var N2Parameters models2.N2Parameters
	N2Parameters.PlmnId = AnMessage.AnParameters.PlmnId
	N2Parameters.EstablishmentCause = AnMessage.AnParameters.EstablishmentCause
	N2Parameters.IABIndication = AnMessage.AnParameters.IABIndication
	N2Parameters.NssaiMappingList = AnMessage.RegistrationRequest.NssaiMappingList
	N2Message.N2Parameters = N2Parameters
	N2Message.RegistrationRequest = AnMessage.RegistrationRequest
	return N2Message
}

func SendN2Message(N2Message models2.N2Message, AmfAddress string, ueContextId string) {
	N2MessageJson, err := json.Marshal(N2Message)
	if err != nil {
		fmt.Println("json marshal err", err)
		return
	}
	reader := bytes.NewReader(N2MessageJson)
	//如果需要测试自签名的证书 这里需要设置跳过证书检测 否则编译报错
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
			//Certificates:
		},
	}
	client := &http.Client{Transport: tr}
	Address := fmt.Sprintf("https://%s/amf/%s/N2Message", AmfAddress, ueContextId)
	resp, err := client.Post(Address,
		"application/json;charset=utf-8",
		reader)
	if err != nil {
		fmt.Println("gnb post error", err)
		return
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("ioutil error", err)
		return
	}
	fmt.Println("Gnb send N2Message succeed")
	fmt.Println(string(body))
}

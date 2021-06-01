package handler

import (
	"../../c_models"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)
func TransferAnMessageToN2Message(AnMessage *c_models.AnMessage) c_models.N2Message{
	var N2Message c_models.N2Message
	var N2Parameters c_models.N2Parameters
	N2Parameters.PlmnId = AnMessage.AnParameters.PlmnId
	N2Parameters.EstablishmentCause = AnMessage.AnParameters.EstablishmentCause
	N2Parameters.IABIndication = AnMessage.AnParameters.IABIndication
	N2Parameters.NssaiMappingList = AnMessage.RegistrationRequest.NssaiMappingList
	N2Message.N2Parameters = N2Parameters
	N2Message.RegistrationRequest = AnMessage.RegistrationRequest
	return N2Message
}

func SendN2Message(N2Message c_models.N2Message,AmfAddress string){
	N2MessageJson,err := json.Marshal(N2Message)
	if err != nil{
		fmt.Println("json marshal err",err)
		return
	}
	reader := bytes.NewReader(N2MessageJson)
	Address := "http://" + AmfAddress + "/amf/N2Message"
	resp,err := http.Post(Address,
		"application/json;charset=utf-8",
		reader)
	if err != nil{
		fmt.Println("gnb post error",err)
		return
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("ioutil error",err)
		return
	}
	fmt.Println("Gnb send N2Message succeed")
	fmt.Println(string(body))
}


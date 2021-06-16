package main

import (
	models "../../models"
	models_amf "../../models_amf"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)
func main() {
	//testPostSmContexts()
	//testN1N2MessageTransfer()
	testUpdateSmContexts()
}

func testPostSmContexts(){
	SmContextCreateData := models.SmContextCreateData{
		Supi: "123456",
		RequestType: models.RequestType(models.EXISTING_PDU_SESSION),
		Dnn: "dnn-123456",
		AnType: models.AccessType("3_GPP_ACCESS"),
		PduSessionId: 123,
	}
	SmContextCreateDataJson, _ := json.Marshal(SmContextCreateData)
	reader := bytes.NewReader(SmContextCreateDataJson)
	rsp, err := http.Post("http://127.0.0.1:8084/sm-contexts/",
		"application/json;charset=utf-8",
		reader)
	if err != nil{
		fmt.Println("http post err:", err)
	}
	defer rsp.Body.Close()
	result, _ := ioutil.ReadAll(rsp.Body)
	var SmContextCreatedData models.SmContextCreatedData
	err = json.Unmarshal(result, &SmContextCreatedData)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
	}
	fmt.Println("response data: " + string(result))
}

func testN1N2MessageTransfer(){
	SmContextCreateData := models.SmContextCreateData{
		Supi: "123456",
		RequestType: models.RequestType(models.EXISTING_PDU_SESSION),
		PduSessionId: 123,
	}
	SmContextCreateDataJson, _ := json.Marshal(SmContextCreateData)
	reader := bytes.NewReader(SmContextCreateDataJson)
	addr := fmt.Sprintf("http://%s:%s/sm-contexts/postTransfer", "127.0.0.1", "8084")
	rsp, err := http.Post(addr, "application/json;charset=utf-8", reader)
	if err != nil{
		fmt.Println("http post err:", err)
	}
	defer rsp.Body.Close()
	result, _ := ioutil.ReadAll(rsp.Body)
	var N1N2MessageTransferRspData models_amf.N1N2MessageTransferRspData
	err = json.Unmarshal(result, &N1N2MessageTransferRspData)
	if err != nil{
		fmt.Println("json.Unmarshal err:", err)
	}
	fmt.Println("resp data: ", string(result))
}

func testUpdateSmContexts() {
	SmContextUpdateData := models.SmContextUpdateData{
		RequestType: models.RequestType(models.INITIAL_REQUEST),
		N2SmInfo: models.RefToBinaryData{
			ContentId: "12345",
		},
	}
	SmContextUpdateDataJson, _ := json.Marshal(SmContextUpdateData)
	reader := bytes.NewReader(SmContextUpdateDataJson)
	amfAddress := fmt.Sprintf("http://%s:%s/sm-contexts/%s", "127.0.0.1", "8084", "nsmf_comm/v1/modify")
	rsp, err := http.Post(amfAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil{
		fmt.Println("http post err:", err)
	}
	if true {}
	defer rsp.Body.Close()
	result, _ := ioutil.ReadAll(rsp.Body)
	var SmContextUpdatedData models.SmContextUpdatedData
	err = json.Unmarshal(result, &SmContextUpdatedData)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
	}
	fmt.Println("response data: " + string(result))
}

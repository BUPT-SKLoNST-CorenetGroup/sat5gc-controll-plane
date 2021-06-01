package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	"../../../c_models"
	"../../../config"
	"../../models"
)

func HandleN2Message(c echo.Context)error{
	/*------------------------------解包------------------------------*/
	result,err := ioutil.ReadAll(c.Request().Body)
	if err != nil{
		fmt.Println("ioutil readall err",err)
		return c.String(http.StatusInternalServerError,"AMF accept N2Message failed")
	}

	var N2Message c_models.N2Message
	err = json.Unmarshal(result,&N2Message)
	if err != nil{
		fmt.Println("json unmarshal err",err)
		return c.String(http.StatusInternalServerError,"New AMF accept N2Message failed")
	}
	c.String(http.StatusInternalServerError,"New AMF accept N2Message succeed")
	fmt.Println(N2Message)
	/*------------------------------主逻辑------------------------------*/
	G5_GUTI := GetG5_GUTI(N2Message.RegistrationRequest)
	if N2Message.RegistrationRequest.UseG5_GUTI == true && GetUEContext(G5_GUTI) == nil{
		//根据N2Message生成UEContextTransferReqData
		UEContextTransferReqData := GenerateUEContextTransferReqData(N2Message)
		UEContextTransferReqDataJson,err := json.Marshal(&UEContextTransferReqData)
		if err != nil{
			fmt.Println("json marshal err",err)
			return err
		}
		reader := bytes.NewReader(UEContextTransferReqDataJson)
		ServiceAddress := fmt.Sprintf("http://%s:%s/ue-contexts/%s/transfer",
										config.Ip,config.NewAmf,G5_GUTI)
		resp,err := http.Post(ServiceAddress,
		"application/json;charset=utf-8",
			reader)
		if err != nil{
			fmt.Println("AMF request transfer service failed")
			return err
		}
		defer resp.Body.Close()
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("ioutil error",err)
			return err
		}
		fmt.Println(string(body))
	}
	return nil
}

func GenerateUEContextTransferReqData(N2Message c_models.N2Message)*models.UeContextTransferReqData{
	var UeContextTransferReqData models.UeContextTransferReqData
	UeContextTransferReqData.Reason = models.TransferReason(N2Message.N2Parameters.EstablishmentCause)
	UeContextTransferReqData.AccessType = GetUEAccessType()
	UeContextTransferReqData.PlmnId = models.PlmnId(N2Message.N2Parameters.PlmnId)
	UeContextTransferReqData.RegistrationRequest = N2Message.RegistrationRequest
	return &UeContextTransferReqData
}
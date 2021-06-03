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
	if N2Message.RegistrationRequest.UseG5_GUTI == true &&
		GetUEContext(G5_GUTI,N2Message.RegistrationRequest.AccessType) == nil{
		//1.请求Old AMF的UeContextTransfer服务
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
			fmt.Println("AMF request UEContextTransfer service failed")
			return err
		}
		defer resp.Body.Close()
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("ioutil error",err)
			return err
		}
		var UEContextTransferRspData models.UeContextTransferRspData
		err = json.Unmarshal(body,&UEContextTransferRspData)
		if err != nil{
			fmt.Println("json unmarshal err",err)
			return err
		}
		fmt.Println("Receive UEContextTransferRspData succeed",UEContextTransferRspData)

		//2.UeContextTransfer服务成功，请求Old AMF的RegistrationStatusUpdate服务
		var UeRegStatusUpdateReqData *models.UeRegStatusUpdateReqData
		if resp.StatusCode == http.StatusOK{
			UeRegStatusUpdateReqData = GenerateUERegStatusUpdateReqData(models.TRANSFERRED)

		}else{
			UeRegStatusUpdateReqData = GenerateUERegStatusUpdateReqData(models.NOT_TRANSFERRED)
		}
		UeRegStatusUpdateReqDataJson,err := json.Marshal(UeRegStatusUpdateReqData)
		if err != nil{
			fmt.Println("json marshl err",err)
			return err
		}
		reader = bytes.NewReader(UeRegStatusUpdateReqDataJson)
		ServiceAddress = fmt.Sprintf("http://%s:%s/ue-contexts/%s/transfer-update",
			config.Ip,config.NewAmf,G5_GUTI)
		resp,err = http.Post(ServiceAddress,
			"application/json;charset=utf-8",
			reader)
		if err != nil{
			fmt.Println("AMF request RegistrationStatusUpdate service failed")
			return err
		}
		defer resp.Body.Close()
		body, err = ioutil.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("ioutil error",err)
			return err
		}
		var RegStatusUpdateRspData models.UeRegStatusUpdateRspData
		err = json.Unmarshal(body,&RegStatusUpdateRspData)
		if err != nil{
			fmt.Println("json unmarshal err",err)
			return err
		}
		fmt.Println("Receive RegStatusUpdateRspData succeed",RegStatusUpdateRspData)
	}else{

	}
	return nil
}

func GenerateUEContextTransferReqData(N2Message c_models.N2Message)*models.UeContextTransferReqData{
	var UeContextTransferReqData models.UeContextTransferReqData
	UeContextTransferReqData.Reason = models.TransferReason(N2Message.N2Parameters.EstablishmentCause)
	UeContextTransferReqData.AccessType = N2Message.RegistrationRequest.AccessType
	UeContextTransferReqData.PlmnId = models.PlmnId(N2Message.N2Parameters.PlmnId)
	UeContextTransferReqData.RegistrationRequest = N2Message.RegistrationRequest
	return &UeContextTransferReqData
}
func GenerateUERegStatusUpdateReqData(TransferStatus models.UeContextTransferStatus)*models.UeRegStatusUpdateReqData{
	var UeRegStatusUpdateReqData models.UeRegStatusUpdateReqData
	UeRegStatusUpdateReqData.TransferStatus = TransferStatus
	return &UeRegStatusUpdateReqData
}
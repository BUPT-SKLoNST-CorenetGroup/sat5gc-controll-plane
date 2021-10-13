package handler

/***************************
**           概要          **
**       处理N2Message     **
****************************/

/***************************
**          标准流程        **
**        UE注册step3      **
**  Registration request  **
**      RAN--->New AMF    **
****************************/

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	config3 "source/skl6g/config"
	config2 "source/skl6g/config/cfginstance"
	models2 "source/skl6g/nf_services/amf/models"
)

//HandleN2Message customized
//功能:处理N2Message
func HandleN2Message(c echo.Context) error {
	var N2Message models2.N2Message
	var ProblemDetails models2.ProblemDetails
	var UEContextTransferRspData models2.UeContextTransferRspData
	var UeRegStatusUpdateReqData *models2.UeRegStatusUpdateReqData
	var RegStatusUpdateRspData models2.UeRegStatusUpdateRspData
	/*------------------------------解包------------------------------*/
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}
	if err = json.Unmarshal(result, &N2Message); err != nil {
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
	}
	Logger.Info("[AMF]UE Registration step 3:Accept N2Message")
	//fmt.Println("N2Message:",N2Message)

	/*------------------------------主逻辑------------------------------*/
	G5_GUTI := TransferG5_GUTI(N2Message.RegistrationRequest.G5_GUTI)
	if N2Message.RegistrationRequest.UseG5_GUTI == true &&
		GetAMFUe(G5_GUTI, N2Message.RegistrationRequest.AccessType) == nil {
		//1.请求Old AMF的UeContextTransfer服务
		//根据N2Message生成UEContextTransferReqData
		UEContextTransferReqData := generateUEContextTransferReqData(N2Message)

		//UEContextTransferReqData压包 & json marshal错误处理
		UEContextTransferReqDataJson, err := json.Marshal(&UEContextTransferReqData)
		if err != nil {
			Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
		}

		//New AMF请求Old AMF的UEContextTransfer服务，从Old AMF中获取所要服务的UE的Context
		reader := bytes.NewReader(UEContextTransferReqDataJson)
		client := &http.Client{Transport: config2.Transport}
		transferServiceAddress := fmt.Sprintf("https://%s:%s/namf-comm/v1/ue-contexts/%s/transfer", config3.Ip, config3.OldAmf, G5_GUTI)
		resp, err := client.Post(transferServiceAddress,
			"application/json;charset=utf-8",
			reader)
		Logger.Info("[AMF]UE Registration step 4:Request UEContextTransfer Service")

		//POST请求错误处理
		if err != nil {
			Logger.Error("[AMF]UE Registration step 4:Request UEContextTransfer Service Failed", zap.Error(err))
			return err
		}
		defer resp.Body.Close()
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
		}

		//http code错误处理
		if resp.StatusCode == http.StatusForbidden {
			Logger.Debug("[AMF]"+string(body), zap.Int("http code", http.StatusForbidden))
		} else if resp.StatusCode == http.StatusNotFound {
			if err := json.Unmarshal(body, &ProblemDetails); err != nil {
				Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
			}
			Logger.Debug("[AMF]Io Util Read All Err", zap.String("problem details", ProblemDetails.Cause))
		}

		//UEContextTransferRspData解包 & json unmarshal错误处理
		if err = json.Unmarshal(body, &UEContextTransferRspData); err != nil {
			Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
		}

		//保存请求得到的UEContext
		SaveUEContext(G5_GUTI, &UEContextTransferRspData.UeContext, UEContextTransferReqData.AccessType)
		Logger.Info("[AMF]UE Registration step 5:Receive UEContextTransfer Service Response")

		//打印UEContextTransferRspData消息
		//fmt.Println("UEContextTransferRspData:",UEContextTransferRspData)

		//2.请求的UeContextTransfer服务成功，请求Old AMF的RegistrationStatusUpdate服务
		if resp.StatusCode == http.StatusOK {
			UeRegStatusUpdateReqData = generateUERegStatusUpdateReqData(models2.TRANSFERRED)
		} else {
			UeRegStatusUpdateReqData = generateUERegStatusUpdateReqData(models2.NOT_TRANSFERRED)
		}

		//UeRegStatusUpdateReqData压包 & json marshal错误处理
		UeRegStatusUpdateReqDataJson, err := json.Marshal(UeRegStatusUpdateReqData)
		if err != nil {
			Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
		}

		//New AMF请求Old AMF的RegistrationStatusUpdate服务，更新Old AMF中UE的注册状态
		reader = bytes.NewReader(UeRegStatusUpdateReqDataJson)
		transferUpdateServiceAddress := fmt.Sprintf("https://%s:%s/namf-comm/v1/ue-contexts/%s/transfer-update", config3.Ip, config3.OldAmf, G5_GUTI)
		resp, err = client.Post(transferUpdateServiceAddress,
			"application/json;charset=utf-8",
			reader)
		Logger.Info("[AMF]UE Registration step 5-1:Request RegistrationStatusUpdate Service")

		//POST请求错误处理
		if err != nil {
			Logger.Error("[AMF]UE Registration step 5-1:Request RegistrationStatusUpdate Service Failed", zap.Error(err))
			return err
		}
		defer resp.Body.Close()
		body, err = ioutil.ReadAll(resp.Body)
		if err != nil {
			Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
		}

		//http code错误处理
		if resp.StatusCode == http.StatusForbidden {
			Logger.Debug("[AMF]"+string(body), zap.Int("http code", http.StatusForbidden))
		} else if resp.StatusCode == http.StatusNotFound {
			if err := json.Unmarshal(body, &ProblemDetails); err != nil {
				Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
			}
			Logger.Debug("[AMF]Io Util Read All Err", zap.String("problem details", ProblemDetails.Cause))
		}

		//RegStatusUpdateRspData解包 & json unmarshal错误处理
		if err = json.Unmarshal(body, &RegStatusUpdateRspData); err != nil {
			Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
		}
		Logger.Info("[AMF]UE Registration step 5-2:Receive RegStatusUpdate Response")

		//打印RegStatusUpdateRspData消息
		//fmt.Println("RegStatusUpdateRspData:",RegStatusUpdateRspData)
	} else {
		//UEContext就在本AMF中，不用请求Old AMF恢复UEContext——跳过step 4,5
	}
	Logger.Info("[AMF]UE Registration Steps 6——20 Skip")
	SendUERegistrationAccept(N2Message.RegistrationRequest)
	return nil
}

//customized
//功能:生成UEContextTransferReqData
func generateUEContextTransferReqData(N2Message models2.N2Message) *models2.UeContextTransferReqData {
	var UeContextTransferReqData models2.UeContextTransferReqData
	UeContextTransferReqData.Reason = N2Message.N2Parameters.EstablishmentCause
	UeContextTransferReqData.AccessType = N2Message.RegistrationRequest.AccessType
	UeContextTransferReqData.PlmnId = N2Message.N2Parameters.PlmnId
	UeContextTransferReqData.RegistrationRequest = N2Message.RegistrationRequest
	return &UeContextTransferReqData
}

//customized
//功能:生成UERegStatusUpdateReqData
func generateUERegStatusUpdateReqData(TransferStatus models2.UeContextTransferStatus) *models2.UeRegStatusUpdateReqData {
	var UeRegStatusUpdateReqData models2.UeRegStatusUpdateReqData
	UeRegStatusUpdateReqData.TransferStatus = TransferStatus
	return &UeRegStatusUpdateReqData
}

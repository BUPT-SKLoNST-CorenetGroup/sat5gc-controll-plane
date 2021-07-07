package handler
/*
*处理N2Message
*/
import (
	"../../../../../../vendor/github.com/labstack/echo"
	"../../../../config"
	"../../models"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

//customized
//功能:处理N2Message
func HandleN2Message(c echo.Context)error{
	/*------------------------------解包------------------------------*/
	result,err := ioutil.ReadAll(c.Request().Body)
	if err != nil{
		fmt.Println("ioutil readall err",err)
		return c.String(http.StatusInternalServerError,"AMF accept N2Message failed")
	}

	var N2Message  models.N2Message
	err = json.Unmarshal(result,&N2Message)
	if err != nil{
		fmt.Println("json unmarshal err",err)
		return c.String(http.StatusInternalServerError,"New AMF accept N2Message failed")
	}
	c.String(http.StatusInternalServerError,"New AMF accept N2Message succeed")
	fmt.Println("Accept N2Message succeed")
	fmt.Println("N2Message:",N2Message)
	/*------------------------------主逻辑------------------------------*/
	G5_GUTI := TransferG5_GUTI(N2Message.RegistrationRequest.G5_GUTI)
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
		//如果需要测试自签名的证书 这里需要设置跳过证书检测 否则编译报错
		tr:=&http.Transport{TLSClientConfig:&tls.Config{InsecureSkipVerify:true},}
		client:=&http.Client{Transport:tr}
		ServiceAddress := fmt.Sprintf("https://%s:%s/namf-comm/v1/ue-contexts/%s/transfer",
										config.Ip,config.OldAmf,G5_GUTI)
		resp,err := client.Post(ServiceAddress,
		"application/json;charset=utf-8",
			reader)
		if err != nil{
			fmt.Println("New AMF request UEContextTransfer service failed")
			return err
		}
		defer resp.Body.Close()
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("ioutil error",err)
			return err
		}
		if resp.StatusCode == http.StatusForbidden{
			fmt.Println(string(body))
			return fmt.Errorf("Old AMF err")
		}else if resp.StatusCode == http.StatusNotFound{
			var ProblemDetails models.ProblemDetails
			err := json.Unmarshal(body,&ProblemDetails)
			if err != nil{
				fmt.Println("json.Marshal ProblemDetails err",err)
				return err
			}
			fmt.Println(ProblemDetails)
			return fmt.Errorf("Old AMF err")
		}
		var UEContextTransferRspData models.UeContextTransferRspData
		err = json.Unmarshal(body,&UEContextTransferRspData)
		if err != nil{
			fmt.Println("json unmarshal err",err)
			return err
		}
		//保存请求得到的UEContext
		SaveUEContext(G5_GUTI,&UEContextTransferRspData.UeContext,UEContextTransferReqData.AccessType)
		fmt.Println("Receive UEContextTransferRspData succeed")
		fmt.Println("UEContextTransferRspData:",UEContextTransferRspData)

		//2.UeContextTransfer服务成功，请求Old AMF的RegistrationStatusUpdate服务
		var UeRegStatusUpdateReqData *models.UeRegStatusUpdateReqData
		if resp.StatusCode == http.StatusOK{
			UeRegStatusUpdateReqData = GenerateUERegStatusUpdateReqData(models.TRANSFERRED)

		}else{
			UeRegStatusUpdateReqData = GenerateUERegStatusUpdateReqData(models.NOT_TRANSFERRED)
		}
		UeRegStatusUpdateReqDataJson,err := json.Marshal(UeRegStatusUpdateReqData)
		if err != nil{
			fmt.Println("json marshal err",err)
			return err
		}
		reader = bytes.NewReader(UeRegStatusUpdateReqDataJson)
		//如果需要测试自签名的证书 这里需要设置跳过证书检测 否则编译报错
		ServiceAddress = fmt.Sprintf("https://%s:%s/namf-comm/v1/ue-contexts/%s/transfer-update",
			config.Ip,config.OldAmf,G5_GUTI)
		resp,err = client.Post(ServiceAddress,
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
		if resp.StatusCode == http.StatusForbidden{
			fmt.Println(string(body))
			return fmt.Errorf("Old AMF err")
		}else if resp.StatusCode == http.StatusNotFound{
			var ProblemDetails models.ProblemDetails
			err := json.Unmarshal(body,&ProblemDetails)
			if err != nil{
				fmt.Println("json.Marshal ProblemDetails err",err)
				return err
			}
			fmt.Println(ProblemDetails)
			return fmt.Errorf("Old AMF err")
		}
		var RegStatusUpdateRspData models.UeRegStatusUpdateRspData
		err = json.Unmarshal(body,&RegStatusUpdateRspData)
		if err != nil{
			fmt.Println("json unmarshal err",err)
			return err
		}
		fmt.Println("Receive RegStatusUpdateRspData succeed")
		fmt.Println("RegStatusUpdateRspData:",RegStatusUpdateRspData)
	}else{
		//UEContext就在本AMF中，不用请求Old AMF恢复UEContext——跳过step 4,5
	}
	fmt.Println("UE registration steps 6——20 skip")
	SendUERegistrationAccept(N2Message.RegistrationRequest)
	return nil
	//http.Request{
	//
	//}
}

//customized
//功能:生成UEContextTransferReqData
func GenerateUEContextTransferReqData(N2Message  models.N2Message)*models.UeContextTransferReqData{
	var UeContextTransferReqData models.UeContextTransferReqData
	UeContextTransferReqData.Reason = N2Message.N2Parameters.EstablishmentCause
	UeContextTransferReqData.AccessType = N2Message.RegistrationRequest.AccessType
	UeContextTransferReqData.PlmnId = N2Message.N2Parameters.PlmnId
	UeContextTransferReqData.RegistrationRequest = N2Message.RegistrationRequest
	return &UeContextTransferReqData
}

//customized
//功能:生成UERegStatusUpdateReqData
func GenerateUERegStatusUpdateReqData(TransferStatus models.UeContextTransferStatus)*models.UeRegStatusUpdateReqData{
	var UeRegStatusUpdateReqData models.UeRegStatusUpdateReqData
	UeRegStatusUpdateReqData.TransferStatus = TransferStatus
	return &UeRegStatusUpdateReqData
}
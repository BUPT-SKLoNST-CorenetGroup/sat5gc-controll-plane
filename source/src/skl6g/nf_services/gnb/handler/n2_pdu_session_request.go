package handler

import (
	"../../amf/models"
	"../../config"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
)

func HandleN2PduSessionRequest(c echo.Context)error{
	var N2PduSessionRequest models.N2PduSessionRequest
	ueContextId := c.Param("ueContextId")
	// 从request中取body
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil.ReadAll err:", err)
		return c.String(http.StatusInternalServerError,"Gnb accept N2PduSessionRequest failed")
	}
	//以json格式解码
	err = json.Unmarshal(result, &N2PduSessionRequest)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
		return c.String(http.StatusInternalServerError,"Gnb accept N2PduSessionRequest failed")
	}
	c.String(http.StatusInternalServerError,"Gnb accept N2PduSessionRequest succeed")
	/*-----------------------------------主逻辑-----------------------------------*/
	//TODO 无

	/*-----------------------------------发送给UE-----------------------------------*/
	//TODO
	var gnb2UeNasMessage = models.Gnb2UeNasMessage{
		PduSessionId: N2PduSessionRequest.PduSessionId,
		N1MessageContainer: N2PduSessionRequest.N1MessageContainer,
	}
	gnb2UeNasMessageJson,err := json.Marshal(gnb2UeNasMessage)
	if err != nil{
		fmt.Println("json marshal err",err)
		return err
	}
	reader := bytes.NewReader(gnb2UeNasMessageJson)
	ueAddress := fmt.Sprintf("http://%s:%s/ue/Gnb2UeNasMessage","127.0.0.1",config.UePort)
	resp, err := http.Post(ueAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil{
		fmt.Println("Gnb send Gnb2UeNasMessage failed")
		return err
	}
	defer resp.Body.Close()
	body,err := ioutil.ReadAll(resp.Body)
	if err != nil{
		fmt.Println("ioutill readall err",err)
		return err
	}
	fmt.Println(string(body))
	/*-----------------------------------返回给AMF-----------------------------------*/
	var n2PDUSessionResponse = models.N2PDUSessionResponse{
		PduSessionId: N2PduSessionRequest.PduSessionId,
		N2SmInformation: N2PduSessionRequest.N2SmInformation,
	}
	n2PDUSessionResponseJson,err := json.Marshal(n2PDUSessionResponse)
	if err != nil{
		fmt.Println("json marshal err",err)
		return err
	}
	reader = bytes.NewReader(n2PDUSessionResponseJson)
	amfAddress := fmt.Sprintf("http://%s:%s/namf-comm/v1/ue-contexts/%s/n1-n2-messages",
		"127.0.0.1",config.NewAmf,ueContextId)
	resp, err = http.Post(amfAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil{
		fmt.Println("Gnb send Gnb2UeNasMessage failed")
		return err
	}
	defer resp.Body.Close()
	body,err = ioutil.ReadAll(resp.Body)
	if err != nil{
		fmt.Println("ioutill readall err",err)
		return err
	}
	fmt.Println(string(body))
	return nil
}
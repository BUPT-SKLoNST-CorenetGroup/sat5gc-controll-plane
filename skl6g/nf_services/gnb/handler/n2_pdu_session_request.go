package handler

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	models2 "source/skl6g/nf_services/amf/models"
)

func HandleN2PduSessionRequest(c echo.Context) error {
	var N2PduSessionRequest models2.N2PduSessionRequest
	ueContextId := c.Param("ueContextId")
	// 从request中取body
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil.ReadAll err:", err)
		return c.String(http.StatusInternalServerError, "Gnb accept N2PduSessionRequest failed")
	}
	//以json格式解码
	err = json.Unmarshal(result, &N2PduSessionRequest)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
		return c.String(http.StatusInternalServerError, "Gnb accept N2PduSessionRequest failed")
	}
	c.String(http.StatusInternalServerError, "Gnb Accept N2 Pdu Session Request")
	/*-----------------------------------主逻辑-----------------------------------*/
	//TODO 无

	/*-----------------------------------发送给UE-----------------------------------*/
	//TODO
	var gnb2UeNasMessage = models2.Gnb2UeNasMessage{
		PduSessionId:       N2PduSessionRequest.PduSessionId,
		N1MessageContainer: N2PduSessionRequest.N1MessageContainer,
	}
	gnb2UeNasMessageJson, err := json.Marshal(gnb2UeNasMessage)
	if err != nil {
		fmt.Println("json marshal err", err)
		return err
	}
	reader := bytes.NewReader(gnb2UeNasMessageJson)
	ueAddress := fmt.Sprintf("http://%s:%s/ue/Gnb2UeNasMessage", config2.Ip, config2.UePort)
	resp, err := http.Post(ueAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil {
		fmt.Println("Gnb send Gnb2UeNasMessage failed")
		return err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("ioutill readall err", err)
		return err
	}
	fmt.Println(string(body))
	/*-----------------------------------返回给AMF-----------------------------------*/
	var n2PDUSessionResponse = models2.N2PDUSessionResponse{
		PduSessionId:    N2PduSessionRequest.PduSessionId,
		N2SmInformation: N2PduSessionRequest.N2SmInformation,
	}
	n2PDUSessionResponseJson, err := json.Marshal(n2PDUSessionResponse)
	if err != nil {
		fmt.Println("json marshal err", err)
		return err
	}
	reader = bytes.NewReader(n2PDUSessionResponseJson)
	amfAddress := fmt.Sprintf("https://%s:%s/amf/%s/UpdateSMContext",
		config2.Ip, config2.NewAmf, ueContextId)
	//如果需要测试自签名的证书 这里需要设置跳过证书检测 否则编译报错
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
			//Certificates:
		},
	}
	client := &http.Client{Transport: tr}
	resp, err = client.Post(amfAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil {
		fmt.Println("Gnb send Gnb2UeNasMessage failed")
		return err
	}
	defer resp.Body.Close()
	body, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("ioutill readall err", err)
		return err
	}
	fmt.Println(string(body))
	return nil
}

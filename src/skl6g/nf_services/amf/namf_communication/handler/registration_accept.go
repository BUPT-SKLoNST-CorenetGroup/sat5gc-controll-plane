package handler
/*
*用于UE注册成功的返回
 */
import (
	"../../../../config"
	"../../models"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/rand"
	"net/http"
)

//customized
//功能:发送Registration Accept Message给UE
func SendUERegistrationAccept(registrationRequest models.RegistrationRequest){
	var registrationAccept *models.RegistrationAccept
	if registrationRequest.RegistrationType == models.UE_INIT_REG ||
		registrationRequest.RegistrationType == models.UE_MOBI_REG ||
		registrationRequest.RegistrationType == models.UE_PERI_REG{
		registrationAccept = GenerateRegistrationAcceptMessage()
	}
	registrationAcceptJson,err := json.Marshal(registrationAccept)
	if err != nil{
		fmt.Println("json marshal err",err)
		return
	}
	reader := bytes.NewReader(registrationAcceptJson)
	gnbServiceAddress := fmt.Sprintf("http://%s:%s/gnb/RegistrationAccept",config.Ip,config.GnbPort)
	resp,err := http.Post(gnbServiceAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil || resp.StatusCode != http.StatusOK{
		fmt.Println("Send registration accept failed")
		return
	}
	defer resp.Body.Close()
	body,err := ioutil.ReadAll(resp.Body)
	if err != nil{
		fmt.Println("ioutil readall err",err)
		return
	}
	fmt.Println(string(body))
}

//customized
//功能:生成Registration Accept Message
func GenerateRegistrationAcceptMessage()*models.RegistrationAccept{
	return &models.RegistrationAccept{
		G5_GUTI: models.G5_GUTI{
			PlmnId: AMF.PlmnId,
			AmfId: AMF.AmfId,
			Tmsi: GenerateRandomTMSI(),
		},
		RegistrtionArea: []models.Tai{
			{
				PlmnId: AMF.PlmnId,
				Tac:"4305",//参考TS29.571 Table 5.4.2-1
			},
		},
		G5_GUTINil: false,
		RegistrtionAreaNil: false,
	}
}

//customized
//功能:随机生成5G-TMSI
func GenerateRandomTMSI()string{
	var tmsi string
	for i:=0;i<8;i++{
		tmsi += string(rand.Intn(10))
	}
	return tmsi
}
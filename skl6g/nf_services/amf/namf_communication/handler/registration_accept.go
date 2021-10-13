package handler

/********************************
**             概要             **
**         UE注册step 21        **
*********************************/

/********************************
**             标准流程          **
**          UE注册step 21       **
**       Registration Accept   **
**           AMF--->RAN         **
*********************************/
import (
	"bytes"
	"encoding/json"
	"fmt"
	"go.uber.org/zap"
	"io/ioutil"
	"math/rand"
	"net/http"
	config2 "source/skl6g/config"
	models2 "source/skl6g/nf_services/amf/models"
)

//SendUERegistrationAccept customized
//功能:发送Registration Accept Message给UE
func SendUERegistrationAccept(registrationRequest models2.RegistrationRequest) {
	var registrationAccept *models2.RegistrationAccept
	if registrationRequest.RegistrationType == models2.UE_INIT_REG ||
		registrationRequest.RegistrationType == models2.UE_MOBI_REG ||
		registrationRequest.RegistrationType == models2.UE_PERI_REG {
		registrationAccept = generateRegistrationAcceptMessage()
	}
	registrationAcceptJson, err := json.Marshal(registrationAccept)
	if err != nil {
		Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
	}
	reader := bytes.NewReader(registrationAcceptJson)
	gnbServiceAddress := fmt.Sprintf("http://%s:%s/gnb/RegistrationAccept", config2.Ip, config2.GnbPort)
	resp, err := http.Post(gnbServiceAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil || resp.StatusCode != http.StatusOK {
		Logger.Error("[AMF]Send Registration Accept Failed")
		return
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
		return
	}
	Logger.Info("[AMF]" + string(body))
}

//customized
//功能:生成Registration Accept Message
func generateRegistrationAcceptMessage() *models2.RegistrationAccept {
	return &models2.RegistrationAccept{
		G5_GUTI: models2.G5_GUTI{
			PlmnId: AMFContext.PlmnId,
			AmfId:  AMFContext.AmfId,
			Tmsi:   generateRandomTMSI(),
		},
		RegistrtionArea: []models2.Tai{
			{
				PlmnId: AMFContext.PlmnId,
				Tac:    "4305", //参考TS29.571 Table 5.4.2-1
			},
		},
		G5_GUTINil:         false,
		RegistrtionAreaNil: false,
	}
}

//customized
//功能:随机生成5G-TMSI
func generateRandomTMSI() string {
	var tmsi string
	for i := 0; i < 8; i++ {
		tmsi += string(rand.Intn(10))
	}
	return tmsi
}

package handler

import (
	"encoding/json"
	"fmt"
	config2 "source/skl6g/config"
	models2 "source/skl6g/nf_services/amf/models"
)

//生成An message json
func GetAnMessageJson() ([]byte, error) {
	//1.编写AnMessage
	AnParameters := GetAnParameters()
	RegistrationRequest := GetRegistrationRequest()
	AnMessage := models2.AnMessage{
		AnParameters:        AnParameters,
		RegistrationRequest: RegistrationRequest,
	}
	//2.将编写AnMessage转化为json
	RegistrationRequestJson, err := json.Marshal(AnMessage)
	if err != nil {
		fmt.Println("json marshal err", err)
		return nil, err
	}
	//3.保存相应的UE信息
	SaveUeInfo(RegistrationRequest.G5_GUTI, RegistrationRequest.AccessType)
	return RegistrationRequestJson, nil
}

//生成An参数
func GetAnParameters() models2.AnParameters {
	AnParameters := models2.AnParameters{
		G5_S_Tmsi: models2.G5_S_Tmsi{
			AmfSetId:   "000",
			AmfPointer: "0",
			Tmsi:       "00000000",
		},
		PlmnId: models2.PlmnId{
			Mcc: "460",
			Mnc: "00",
		},
		Snssai: models2.Snssai{
			Sst: 1,
			Sd:  "",
		},
		EstablishmentCause: models2.INIT_REG,
	}
	return AnParameters
}

//生成注册请求
func GetRegistrationRequest() models2.RegistrationRequest {
	RegistrationRequest := models2.RegistrationRequest{
		RegistrationType: models2.UE_INIT_REG,
		G5_GUTI: models2.G5_GUTI{
			PlmnId: models2.PlmnId{
				Mcc: "460", //中国
				Mnc: "00",  //中国移动
			},
			AmfId: models2.AmfId{
				AmfRegionId: "00",
				AmfSetId:    "000",
				AmfPointer:  "0",
			},
			Tmsi: "00000000",
		},
		Pei: config2.Pei,
		Supi: models2.Supi{
			PlmnId: models2.PlmnId{
				Mcc: "460",
				Mnc: "00",
			},
			Msin: "1357924680",
		},
		UseG5_GUTI: true,
		AccessType: models2.G3PP_ACCESS,
	}
	return RegistrationRequest
}

//保存UE相关信息
func SaveUeInfo(guti models2.G5_GUTI, accesstype models2.AccessType) {
	UeInfo.G5GUTI = guti.PlmnId.Mcc +
		guti.PlmnId.Mnc +
		guti.AmfId.AmfRegionId +
		guti.AmfId.AmfSetId +
		guti.AmfId.AmfPointer +
		guti.Tmsi
	UeInfo.AccessType = accesstype
}

package handler

import (
	"../../amf/models"
	"encoding/json"
	"fmt"
)

//生成An message json
func GetAnMessageJson()([]byte,error){
	//1.编写AnMessage
	AnParameters := GetAnParameters()
	RegistrationRequest := GetRegistrationRequest()
	AnMessage := models.AnMessage{
		AnParameters: AnParameters,
		RegistrationRequest: RegistrationRequest,
	}
	//2.将编写AnMessage转化为json
	RegistrationRequestJson,err := json.Marshal(AnMessage)
	if err != nil{
		fmt.Println("json marshal err",err)
		return nil,err
	}
	return RegistrationRequestJson,nil
}

//生成An参数
func GetAnParameters() models.AnParameters{
	AnParameters := models.AnParameters{
		G5_S_Tmsi: models.G5_S_Tmsi{
			AmfSetId: "000",
			AmfPointer: "0",
			Tmsi: "00000000",
		},
		PlmnId: models.PlmnId{
			Mcc: "460",
			Mnc: "00",
		},
		Snssai: models.Snssai{
			Sst: 1,
			Sd: "",
		},
	}
	return AnParameters
}
//生成注册请求
func GetRegistrationRequest() models.RegistrationRequest{
	RegistrationRequest := models.RegistrationRequest{
		RegistrationType: models.UE_INIT_REG,
		G5_GUTI: models.G5_GUTI{
			PlmnId: models.PlmnId{
				Mcc: "460",//中国
				Mnc: "00",//中国移动
			},
			AmfId: models.AmfId{
				AmfRegionId: "00",
				AmfSetId: "000",
				AmfPointer: "0",
			},
			Tmsi: "00000000",
		},
		UseG5_GUTI: true,
	}
	return RegistrationRequest
}
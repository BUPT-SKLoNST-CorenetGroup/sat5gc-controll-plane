package handler

import (
	"../../c_models"
	"encoding/json"
	"fmt"
)

//生成An message json
func GetAnMessageJson()([]byte,error){
	//1.编写AnMessage
	AnParameters := GetAnParameters()
	RegistrationRequest := GetRegistrationRequest()
	AnMessage := c_models.AnMessage{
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
func GetAnParameters() c_models.AnParameters{
	AnParameters := c_models.AnParameters{
		G5_S_Tmsi: c_models.G5_S_Tmsi{
			AmfSetId: "000",
			AmfPointer: "0",
			Tmsi: "00000000",
		},
		PlmnId: c_models.PlmnId{
			Mcc: "460",
			Mnc: "00",
		},
		Snssai: c_models.Snssai{
			Sst: 1,
			Sd: "",
		},
	}
	return AnParameters
}
//生成注册请求
func GetRegistrationRequest() c_models.RegistrationRequest{
	RegistrationRequest := c_models.RegistrationRequest{
		RegistrationType: c_models.UE_INIT_REG,
		G5_GUTI: c_models.G5_GUTI{
			PlmnId: c_models.PlmnId{
				Mcc: "460",//中国
				Mnc: "00",//中国移动
			},
			AmfId: c_models.AmfId{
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
package handler

import (
	"encoding/json"
	"fmt"
	"source/src/skl6g/nf_services/amf/models"
)

//生成NasMessage的json格式
func GetNasMessageJson() ([]byte, error) {
	PDUSessionEstablishmentRequest := GetPDUSessionEstablishmentRequest()
	NasMessage := models.NasMessage{
		Snssai: []models.Snssai{
			{
				Sst: 255,
				Sd:  "19cde0",
			},
		},
		Dnn:                            "",
		PduSessionId:                   PDUSessionEstablishmentRequest.PduSessionId,
		PduSessionType:                 PDUSessionEstablishmentRequest.PduSessionType,
		PduSessionEstablishmentRequest: *PDUSessionEstablishmentRequest,
		AccessType:                     UeInfo.AccessType,
	}
	NasMessageJson, err := json.Marshal(NasMessage)
	if err != nil {
		fmt.Println("json marshal err", err)
		return nil, err
	}
	return NasMessageJson, nil
}

//生成PDUSessionEstablishmentRequest
func GetPDUSessionEstablishmentRequest() *models.PduSessionEstablishmentRequest {
	return &models.PduSessionEstablishmentRequest{
		PduSessionId:                       GeneratePduSessionId(),
		PduSessionType:                     models.Initial_Request,
		IntegrityProtectionMaximumDataRate: 123, //随意定义的
	}
}

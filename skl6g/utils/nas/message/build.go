package message

import (
	models "source/skl6g/nf_services/amf/models"
	"source/skl6g/utils/nas/utils"
)

import "C"


func BuildDLNASTransport(ue *models.AMFUe,payloadContainerType utils.PayloadContainer,args ...interface{})([]byte,error){
	switch payloadContainerType{
	case utils.PayloadContainerN1SMInformation:{
		pduSessionId := args[0].(int32)
		payloadContainerType := args[1].(utils.PayloadContainer)
		n1MessageContainer := args[2].(models.N1MessageContainer)
	}
	}
	return nil,nil
}
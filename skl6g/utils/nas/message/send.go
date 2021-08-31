package message

import (
	"go.uber.org/zap"
	"source/skl6g/nf_services/amf/models"
	"source/skl6g/utils/nas/utils"
	"source/skl6g/nf_services/amf/namf_communication/handler"
)

func SendDLNASTransport(ue *models.AMFUe,payloadContainerType utils.PayloadContainer,args ...interface{})error{
	switch payloadContainerType{
	case utils.PayloadContainerN1SMInformation:{
		mes,err :=BuildDLNASTransport(ue,payloadContainerType,args)
		if err != nil{
			handler.Logger.Error("[NAS]Send DL NAS Transport err",zap.Error(err))
			return err
		}
	}
	}
}
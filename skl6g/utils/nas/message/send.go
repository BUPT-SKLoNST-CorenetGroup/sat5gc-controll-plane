package message

import (
	"go.uber.org/zap"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
	NGAPMessage "source/skl6g/utils/ngap/message"
)

//todo 参数可以后面再斟酌一下
func SendRegistrationAccept(ue *models.AMFUe, accessType models.AccessType) {
	AMFHandler.Logger.Info("[NAS]Send Registration Accept")

	nasMsg, msgLen, err := BuildRegistrationAccept(ue, accessType)

	if err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
		return
	}

	if ue.UeContextRequest {
		NGAPMessage.SendInitialContextSetupRequest(ue.AMFRan, ue, accessType, nasMsg[0:msgLen])
	} else {
		//todo 发送DownLinkNasTransport
		AMFHandler.Logger.Error("[NAS]Unsuppoted without UeContextRequest")
	}

	//todo 各种Timer设置
}

func SendDLNasTransport(ue *models.AMFUe, messageType utils.MessageType, args ...interface{}) error {
	switch messageType {
	case utils.PDUSessionEstablishmentAccept:
		{
			nasMsg, msgLen, err := BuildDLNasTransport(ue, messageType, args)
			if err != nil {
				AMFHandler.Logger.Error("[NAS]Send DL Nas Transport err", zap.Error(err))
				return err
			}
			NGAPMessage.SendPDUSessionResourceSetupRequest(ue.AMFRan, ue, nasMsg[0:msgLen])
		}
	}
	return nil
}

func SendAuthenticationRequest(ue *models.AMFUe) {
	if ue == nil {
		AMFHandler.Logger.Error("AmfUe is nil")
		return
	}
	AMFHandler.Logger.Info("[NAS] Send Authentication Request")
	nasMsg, err := BuildAuthenticationRequest(ue)
	if err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
		return
	}
	NGAPMessage.SendDLNasTransport(ue.AMFRan, ue, nasMsg)
	//todo T3560
}

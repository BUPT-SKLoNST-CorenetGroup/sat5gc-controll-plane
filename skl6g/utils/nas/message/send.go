package message

import (
	"go.uber.org/zap"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
	NGAPMessage "source/skl6g/utils/ngap/message"
	"source/skl6g/utils/ngap/service"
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

func SendDownLinkNasTransport(ran *models.AMFRan, ue *models.AMFUe, accessType models.AccessType, nasMsg []byte) {
	AMFHandler.Logger.Info("[NGAP]send DownLinkNasTransport to " + ran.Conn.RemoteAddr().String())
	pdu, err := BuildDownLinkNasTransport(ue, accessType, nasMsg)
	if err != nil {
		AMFHandler.Logger.Error("[NGAP]build DL Nas Transport err: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}

func SendAuthenticationRequest(ue *models.AMFUe, accessType models.AccessType) {
	if ue == nil {
		AMFHandler.Logger.Error("AmfUe is nil")
	}
	AMFHandler.Logger.Info("[NAS] Send Authentication Request")
	nasMsg, msgLen, err := BuildAuthenticationRequest(ue, accessType)
	if err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
	}
	SendDownLinkNasTransport(ue.AMFRan, ue, accessType, nasMsg[0:msgLen])
	//todo T3560
}

func SendSecurityModeCommand(ue *models.AMFUe, accessType models.AccessType) {

	AMFHandler.Logger.Info("[NAS] Send Security Mode Command")
	nasMsg, msgLen, err := BuildSecurityModeCommand(ue, accessType)
	if err != nil {
		AMFHandler.Logger.Error(err.Error())
	}
	SendDownLinkNasTransport(ue.AMFRan, ue, accessType, nasMsg[0:msgLen])

}

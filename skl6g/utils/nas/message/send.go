package message

import (
	"go.uber.org/zap"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
	NGAPMessage "source/skl6g/utils/ngap/message"
)

//todo 参数可以后面再斟酌一下
func SendRegistrationAccept(ue models.AMFUe, accessType models.AccessType) {
	AMFHandler.Logger.Info("[NAS]Send Registration Accept")

	nasMsg, err := BuildRegistrationAccept(ue, accessType)

	if err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
		return
	}

	if ue.UeContextRequest {
		NGAPMessage.SendInitialContextSetupRequest(ue.AMFRan, ue, accessType, nasMsg)
	} else {
		//todo 发送DownLinkNasTransport
		AMFHandler.Logger.Error("[NAS]Unsuppoted without UeContextRequest")
	}

	//todo 各种Timer设置
}

func SendDLNASTransport(ue *models.AMFUe, payloadContainerType utils.PayloadContainer, args ...interface{}) error {
	switch payloadContainerType {
	case utils.PayloadContainerN1SMInformation:
		{
			mes, err := BuildDLNASTransport(ue, payloadContainerType, args)
			if err != nil {
				AMFHandler.Logger.Error("[NAS]Send DL NAS Transport err", zap.Error(err))
				return err
			}
		}
	}
}

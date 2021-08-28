package nas

import "C"
import (
	"errors"
	"source/skl6g/nf_services/amf/models"
	"source/skl6g/utils/nas/handler"
)
import AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
import "source/skl6g/utils/nas/utils"

//todo: 参数可以再斟酌一下
func handleNAS(ue *models.AMFUe, procedureCode C.long, NASPDU []byte) {
	//解码，C.truct_DecodeStruct
	if ue == nil {
		AMFHandler.Logger.Error("[NAS]RanUe is nil")
		return
	}

	if NASPDU == nil {
		AMFHandler.Logger.Error("[NAS]NAS PDU is nil")
		return
	}

	//todo: 这里是随便写的，到时候还是要具体修改
	plainMsg := C.struct_DecodeStruct(NASPDU)

	var accessType string
	if ue.AccessType["3GPP_ACCESS"] {
		accessType = "3GPP_ACCESS"
	} else {
		accessType = "NON_3GPP_ACCESS"
	}
	if err := Dispatch(ue, models.AccessType(accessType), procedureCode, plainMsg); err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
	}
}

//todo: 参数可以再斟酌一下
func Dispatch(ue *models.AMFUe, accessType models.AccessType, procedureCode C.long, plainMsg C.struct_DecodeStruct) error {
	//在dispatch里面根据不同的gmm.messageType选择对应的handler
	var msgType uint8
	var err error
	if msgType, err = utils.GetMessageType(plainMsg); err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
	}

	//todo 根据ue的状态调用对应的handler，如果ue在错误的状态遇到了错误的报文，那么要报错
	// 在ueNAS状态机中设置一个新的event——RecivedGMMMsg，在这个函数中进行判断当前ue的状态是否正确并根据msg type执行不同操作。
	switch msgType {
	case utils.MessageTypeRegistrationRequest:
		if err := handler.HandleRegistrationRequest(ue, accessType, procedureCode, plainMsg); err != nil {
			return err
		}
	case utils.MessageTypeAuthenticationResponse:
		handler.HandleAuthenticationResponse(ue, accessType, procedureCode, plainMsg)
	case utils.MessageTypeSecurityModeCommand:
		handler.HandleSecurityModeCommand(ue, accessType, procedureCode, plainMsg)
	case utils.MessageTypeULNASTransport:
		handler.HandleULNASTransport(ue, accessType, procedureCode, plainMsg)
	case utils.MessageTypeRegistrationComplete:
		handler.HandleRegistrationComplete(ue, accessType, procedureCode, plainMsg)
	case utils.MessageTypePDUSessionEstablishmentRequest:
		handler.HandlePDUSessionEstablishmentRequest(ue, accessType, procedureCode, plainMsg)
	default:
		AMFHandler.Logger.Error("[NAS]Unsupported message type")
		return errors.New("Unsupported message type")
	}
	return nil
}

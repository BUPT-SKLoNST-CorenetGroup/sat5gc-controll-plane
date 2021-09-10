package handler

/*
#cgo LDFLAGS: -lnas
#include "../nasMessage.h"
*/
import "C"
import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"

	//"source/skl6g/utils/nas/utils"
	"unsafe"
)

func HandleSecurityModeComplete(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) error {
	AMFHandler.Logger.Info("[NAS]handle Security Mode Complete")
	if ue == nil {
		AMFHandler.Logger.Error("[NAS]AmfUe is nil")
		return errors.New("AmfUe is nil")
	}
	plainMsg1 := (*C.struct_DecodeStruct)(plainMsg)
	securityModeComplete := (*C.struct_ParamSecureModeComplete)(plainMsg1.paramSecureModeComplete)
	// TS 33.501 6.7.2
	if ue.SecurityContextIsValid() {
		// update Kgnb/Kn3iwf
	}
	//0 is empty
	if securityModeComplete.imeiSV != 0 {
		newimeiSV := InToByte(uint64(securityModeComplete.imeiSV))
		ue.Pei = PeiToString(newimeiSV)
	}
	//TODO: AMF shall set the NAS COUNTs to zero if horizontal derivation of KAMF is performed
	if securityModeComplete.hascontainer != false {
		//AMF 应通过将包含在 NAS 消息容器 IE 中的 REGISTRATION REQUEST 消息视为触发该过程的消息来完成正在进行的注册过程。
		//，则REGISTRATION REQUEST 消息中包含的 5GMM 能力 IE 指示“支持 S1 模式”并且 AMF 支持 N26 接口，AMF
		//调用dispatch
		//nas.Dispatch(ue, accessType, procedureCode, plainMsg)
		plainMsg2 := (*C.struct_DecodeStruct)(plainMsg)
		msgType := utils.MessageType(plainMsg2.messageType)

		//todo 根据ue的状态调用对应的handler，如果ue在错误的状态遇到了错误的报文，那么要报错
		// 在ueNAS状态机中设置一个新的event——RecivedGMMMsg，在这个函数中进行判断当前ue的状态是否正确并根据msg type执行不同操作。
		switch msgType {
		case utils.RegistrationRequest:
			if err := HandleRegistrationRequest(ue, accessType, procedureCode, plainMsg); err != nil {
				return err
			}
		case utils.AuthenticationResponse:
			HandleAuthenticationResponse(ue, accessType, procedureCode, plainMsg)
		case utils.SecurityModeComplete:
			if err := HandleSecurityModeComplete(ue, accessType, procedureCode, plainMsg); err != nil {
				return err
			}
		case utils.ULNASTransport:
			HandleULNASTransport(ue, accessType, procedureCode, plainMsg)
		case utils.RegistrationComplete:
			HandleRegistrationComplete(ue, accessType, procedureCode, plainMsg)
		case utils.PDUSessionEstablishmentRequest:
			HandlePDUSessionEstablishmentRequest(ue, accessType, procedureCode, plainMsg)
		default:
			AMFHandler.Logger.Error("[NAS]Unsupported message type")
			return errors.New("Unsupported message type")
		}
	}
	ue.NASFSM.Event("SecurityModeSuccess", ue, ue.NASFSM.Current())
	return nil
}

func PeiToString(buf []byte) string {

	var prefix string

	typeOfIdentity := buf[0] & 0x07
	if typeOfIdentity == 0x03 {
		prefix = "imei-"
	} else {
		prefix = "imeisv-"
	}

	oddIndication := (buf[0] & 0x08) >> 3

	digit1 := (buf[0] & 0xf0)

	tmpBytes := []byte{digit1}

	for _, octet := range buf[1:] {
		digitP := octet & 0x0f
		digitP1 := octet & 0xf0

		tmpBytes[len(tmpBytes)-1] += digitP
		tmpBytes = append(tmpBytes, digitP1)
	}

	digitStr := hex.EncodeToString(tmpBytes)
	digitStr = digitStr[:len(digitStr)-1] // remove the last digit

	if oddIndication == 0 { // even digits
		digitStr = digitStr[:len(digitStr)-1] // remove the last digit
	}

	return prefix + digitStr
}
func InToByte(n uint64) []byte {
	x := uint64(n)
	bytesBuffer := bytes.NewBuffer([]byte{})
	binary.Write(bytesBuffer, binary.BigEndian, x)
	return bytesBuffer.Bytes()
}

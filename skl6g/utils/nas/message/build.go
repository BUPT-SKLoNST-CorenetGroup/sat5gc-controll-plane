package message

/*
#cgo LDFLAGS: -lnas
#include "../nasMessage.h"
#include "../nasEncode.h"
*/
import "C"
import (
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
	"unsafe"
)

func BuildRegistrationAccept(ue *models.AMFUe, accessType models.AccessType) ([]byte, int, error) {
	var registrationAccept *C.struct_MessageRegistrationAccept
	registrationAccept = (*C.struct_MessageRegistrationAccept)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_MessageRegistrationAccept)))
	registrationAccept.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
	registrationAccept.securityHeaderType = C.NOT_PROTECTED
	registrationAccept.messageType = C.REGISTRATION_ACCEPT

	//设置registrationResult
	var registrationResult *C.struct_FiveGSRegistrationResult
	registrationResult = (*C.struct_FiveGSRegistrationResult)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSRegistrationResult)))
	registrationResult.ieId = 0x00 //不应该有这个值啊？！
	registrationResult.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*registrationResult.length = 0x01
	registrationResult.smsstatus = C.SMS_NOT_ALLOWED //todo SMS相关的目前都是not Supported
	if accessType == models.G3PP_ACCESS {
		registrationResult.resultVal = 0x01
	} else if accessType == models.NON_3_GPP_ACCESS {
		registrationResult.resultVal = 0x02
	}
	registrationAccept.fiveGSRegistrationResult = registrationResult

	//设置5GS mobile identity
	var mobileIdentity *C.struct_FiveGSMobileIdentity
	mobileIdentity = (*C.struct_FiveGSMobileIdentity)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSMobileIdentity)))
	mobileIdentity.ieId = C.FIVEGS_MOBILE_IDENTITY
	mobileIdentity.supiFormat = C.IMSI //todo 其实是需要判断的
	if ue.Guti.Tmsi != "" {            //if guti is not null
		mobileIdentity.typeIdentity = C.FIVEG_GUTI
		mobileIdentity.mcc = C.uint16_t(utils.SetMCC(ue.Guti.PlmnId.Mcc, ue.Guti.PlmnId.Mnc))                        //类型转换 uint16
		mobileIdentity.mnc = C.uint16_t(utils.SetMNC(ue.Guti.PlmnId.Mcc, ue.Guti.PlmnId.Mnc))                        //类型转换 uint16
		mobileIdentity.amfRegionID = C.uint8_t(utils.SetAMFRegionId(ue.Guti.AmfId.AmfRegionId))                      //类型转换
		mobileIdentity.amfSetID = C.uint16_t(utils.SetAMFSetId(ue.Guti.AmfId.AmfSetId, ue.Guti.AmfId.AmfPointer))    //类型转换
		mobileIdentity.amfPointer = C.uint8_t(utils.SetAMFPointer(ue.Guti.AmfId.AmfPointer, ue.Guti.AmfId.AmfSetId)) //类型转换
		mobileIdentity.fivegTMSI = C.uint32_t(utils.SetTmsi(ue.Guti.Tmsi))                                           //类型转换
	} else {
		AMFHandler.Logger.Error("[NAS]Unsupported build type")
	}
	mobileIdentity.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*mobileIdentity.length = 0x0b
	registrationAccept.fiveG_GUTI = mobileIdentity

	//TAI List
	if len(ue.RegistrationArea) >= 0 { //todo 判断逻辑应该是>0, 使用ngap中gnb传送的loacation地址作为Registration Area
		//todo 暂时是写死的，需要修改
		var taiList *C.struct_FiveGSTrackingAreaIdentityList
		taiList = (*C.struct_FiveGSTrackingAreaIdentityList)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSTrackingAreaIdentityList)))
		taiList.ieId = C.FIVEGS_TRACKING_AREA_IDENTITY_LIST
		taiList.listElementType = C.NON_CONSECUTIVE_TAC_LIST_FOR_ONE_PLMN_OR_SNPN
		taiList.elementNum = 0x01
		taiList.mcc = C.uint32_t(utils.SetMCC(ue.Guti.PlmnId.Mcc, ue.Guti.PlmnId.Mnc)) //类型转换 uint32
		taiList.mnc = C.uint32_t(utils.SetMNC(ue.Guti.PlmnId.Mcc, ue.Guti.PlmnId.Mnc)) //类型转换 uint32
		taiList.tai = 0x0001
		taiList.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
		*taiList.length = 0x05
		registrationAccept.TAIlist = taiList
	}

	//Allowed Nssai
	if len(ue.AllowedNssai.AllowedSnssaiList) > 0 { //todo 目前是写死的
		var allowedNssai *C.struct_NSSAI
		allowedNssai = (*C.struct_NSSAI)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_NSSAI)))
		allowedNssai.ieId = C.ALLOWED_NSSAI
		allowedNssai.SSNASI = 0x01010203
		allowedNssai.S_length = 0x04
		allowedNssai.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
		*allowedNssai.length = 0x01
		registrationAccept.selecedNSSAI = allowedNssai
	}

	//GPRS Timer 3 - T3512 value
	if accessType == models.G3PP_ACCESS && ue.T3512Value != 0 {
		//todo 目前是写死的
		var GPRST3512Value *C.struct_GPRSTimer2
		GPRST3512Value = (*C.struct_GPRSTimer2)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_GPRSTimer2)))
		GPRST3512Value.ieId = 0x5e
		GPRST3512Value.val = 0x06 //十分钟为单位
		GPRST3512Value.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
		*GPRST3512Value.length = 0x01
		registrationAccept.T3512 = GPRST3512Value
	}

	//GPRS Timer 2 - T3502 value
	if ue.T3502Value != 0 {
		//todo 目前是写死的
		var GPRST3502Value *C.struct_GPRSTimer2
		GPRST3502Value = (*C.struct_GPRSTimer2)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_GPRSTimer2)))
		GPRST3502Value.ieId = 0x16
		GPRST3502Value.val = 0x2c //1秒为单位
		GPRST3502Value.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
		*GPRST3502Value.length = 0x01
		registrationAccept.T3502 = GPRST3502Value
	}

	var encodeBuf *C.struct_EncodeBuffer
	encodeBuf = (*C.struct_EncodeBuffer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_EncodeBuffer)))
	//C.messageRegistrationAcceptEncode(encodeBuf, registrationAccept) //Encode planMsg
	//todo 判断是否需要security header
	//构造security protected message
	var secureMessage *C.struct_SecureNasMessage
	secureMessage = (*C.struct_SecureNasMessage)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SecureNasMessage)))
	secureMessage.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
	secureMessage.securityHeaderType = C.INTEGRITY_PROTECTED_AND_CIPHERED
	secureMessage.sequenceNumber = 0x01
	secureMessage.messageAuthenticationCode = 0x43b81cd7
	secureMessage.messageType = C.REGISTRATION_ACCEPT
	secureMessage.plainNasMessage = unsafe.Pointer(registrationAccept)
	C.secureMessageEncode(encodeBuf, secureMessage)

	var pduLen int = int(encodeBuf.len)
	return C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen)), pduLen, nil

	//tmp := []byte{0x01, 0x02}
	//return tmp, nil
}

func BuildDLNasTransport(ue *models.AMFUe, messageType utils.MessageType, args ...interface{}) ([]byte, error) {
	switch messageType {
	case utils.DLNASTransport:
		{
			//pduSessionId := args[0].(int32)
			//payloadContainerType := args[1].(utils.PayloadContainer)
			//n1MessageContainer := args[2].(models.N1MessageContainer)
		}
	}
	return nil, nil
}

func BuildAuthenticationRequest(ue *models.AMFUe) ([]byte, error) {
	tmp := []byte{0x01, 0x02}
	return tmp, nil
}

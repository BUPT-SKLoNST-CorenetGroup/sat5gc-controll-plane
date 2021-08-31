package message

import "C"
import (
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
	"unsafe"
)

func BuildRegistrationAccept(ue models.AMFUe, accessType models.AccessType) ([]byte, error) {
	var registrationAccept C.struct_MessageRegistrationAccept
	// registrationAccept = C.struct_MessageRegistrationAccept*(C.calloc(1, C.sizeof_struct_MessageRegistrationAccept))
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
		mobileIdentity.mcc = ue.Guti.PlmnId.Mcc                //todo 这肯定是错的,类型转换，为什么是uint16
		mobileIdentity.mnc = ue.Guti.PlmnId.Mnc                //todo 这肯定是错的,类型转换，为什么是uint16
		mobileIdentity.amfRegionID = ue.Guti.AmfId.AmfRegionId //todo 这肯定是错的,类型转换
		mobileIdentity.amfSetID = ue.Guti.AmfId.AmfSetId       //todo 这肯定是错的,类型转换
		mobileIdentity.amfPointer = ue.Guti.AmfId.AmfPointer   //todo 这肯定是错的,类型转换
		mobileIdentity.fivegTMSI = ue.Guti.Tmsi                //todo 这肯定是错的,类型转换
	} else {
		AMFHandler.Logger.Error("[NAS]Unsupported build type")
	}
	mobileIdentity.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*mobileIdentity.length = 0x0b
	registrationAccept.fiveG_GUTI = mobileIdentity

	//TAI List
	if len(ue.RegistrationArea) > 0 {
		//todo 暂时是写死的，需要修改
		var taiList *C.struct_FiveGSTrackingAreaIdentityList
		taiList = (*C.struct_FiveGSTrackingAreaIdentityList)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSTrackingAreaIdentityList)))
		taiList.ieId = C.FIVEGS_TRACKING_AREA_IDENTITY_LIST
		taiList.listElementType = C.NON_CONSECUTIVE_TAC_LIST_FOR_ONE_PLMN_OR_SNPN
		taiList.elementNum = 0x01
		taiList.mcc = ue.Guti.PlmnId.Mcc //todo 这肯定是错的,类型转换，为什么是uint32
		taiList.mnc = ue.Guti.PlmnId.Mnc //todo 这肯定是错的,类型转换，为什么是uint32
		taiList.tai = 0x0001
	}

	//Allowed Nssai

	//GPRS Timer 3 - T3512 value

	//GPRS Timer 2 - T3502 value

	tmp := []byte{0x01, 0x02}
	return tmp, nil
}

func BuildDLNASTransport(ue *models.AMFUe, payloadContainerType utils.PayloadContainer, args ...interface{}) ([]byte, error) {
	switch payloadContainerType {
	case utils.PayloadContainerN1SMInformation:
		{
			pduSessionId := args[0].(int32)
			payloadContainerType := args[1].(utils.PayloadContainer)
			n1MessageContainer := args[2].(models.N1MessageContainer)
		}
	}
	return nil, nil
}

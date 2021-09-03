package handler

import "C"
import (
	"errors"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas"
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
	if securityModeComplete.IMEISV != nil {
		AMFHandler.Logger.Debug("receieve IMEISV")
		var imeiSV uint64 = uint64(securityModeComplete.imeiSV)
		ue.Pei = string(imeiSV)
	}
	// TODO: AMF shall set the NAS COUNTs to zero if horizontal derivation of KAMF is performed
	if securityModeComplete.NASMessageContainer != nil {
		//AMF 应通过将包含在 NAS 消息容器 IE 中的 REGISTRATION REQUEST 消息视为触发该过程的消息来完成正在进行的注册过程。
		//，则REGISTRATION REQUEST 消息中包含的 5GMM 能力 IE 指示“支持 S1 模式”并且 AMF 支持 N26 接口，AMF
		//调用dispatch
		nas.Dispatch(ue, accessType, procedureCode, plainMsg)
	}
	ue.NASFSM.Event("SecurityModeSuccess", ue, ue.NASFSM.Current())
	return nil
}

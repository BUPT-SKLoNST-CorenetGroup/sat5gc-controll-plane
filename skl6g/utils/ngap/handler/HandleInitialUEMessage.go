package handler

/*
#cgo LDFLAGS: -lngap
#include "../asn/NGAP-PDU.h"
#include "../ngapIE.h"
#include "../decode.h"
#include "../encode.h"
#include "../ngapMsg.h"
*/
import "C"
import (
	models2 "source/skl6g/nf_services/amf/models"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas"
	"strconv"
	"unsafe"
)
func HandleInitialUEMessage(ran *models2.AMFRan, pdu unsafe.Pointer) {
	handler2.Logger.Info("HandleInitialUEMessage")
	if ran == nil {
		handler2.Logger.Error("[NGAP]ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		handler2.Logger.Error("[NGAP]msg is nil")
		return
	}

	rANUENGAPID := C.getInitialUEMessage_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		handler2.Logger.Error("[NGAP]RAN_UE_NGAP_ID is nil")
	}
	ranuengapid := int64(*rANUENGAPID)
	ranUE := handler2.RANUEFindbyRANUENGAPID(ran, ranuengapid)

	//todo: 如果ranUE包含在ran中，但是AMFue中并没有对应的值，则需要对其清楚ranUE的信息并重新建立ranUE

	if ranUE == nil {
		var err error
		ranUE, err = handler2.NewRANUE(ran, ranuengapid)
		nas.InitUEFSM(ranUE)
		if err != nil {
			handler2.Logger.Error("[NGAP] newRANUE Error: "+err.Error())
		}
		//todo: 如果有其他optional的字段的话，还有有其他逻辑
		//todo: 如何添加AMFUE到AMFcontext中
	}
	//todo: 如何添加AMFUE到AMFcontext中

	//todo: 更新UserLocationInformation

	rRCEstablishmentCause := C.getInitialUEMessage_RRCEstablishmentCause(msg)
	if rRCEstablishmentCause != nil {
		ranUE.RRCEstalishmentCause = strconv.Itoa(int(*rRCEstablishmentCause))
		handler2.Logger.Info("[NGAP]Initial UE Message: rrc establishment cause is "+ ranUE.RRCEstalishmentCause)
	}

	uEcontextRequest := C.getInitialUEMessage_UEContextRequest(msg)
	if uEcontextRequest != nil {
		handler2.Logger.Info("Trigger initial Context Setup Procedure")
		ranUE.UeContextRequest = true
	} else {
		ranUE.UeContextRequest = false
	}

	//todo: 也许需要存储对应的intialUEMESSAGE



	nASPDU := C.getInitialUEMessage_NAS_PDU(msg)
	if nASPDU == nil {
		handler2.Logger.Error("[NGAP]Initial UE Message: lack of NAS PDU")
	} else {
		//todo: handle NAS 提供参数（ranUE，ngap_TYPE C.long, nasPDU）
		var procedureCode C.int = 15
		nas.HandleNAS(ranUE, unsafe.Pointer(&procedureCode), C.GoBytes(unsafe.Pointer(nASPDU.buf), C.int(nASPDU.size)))
	}
}

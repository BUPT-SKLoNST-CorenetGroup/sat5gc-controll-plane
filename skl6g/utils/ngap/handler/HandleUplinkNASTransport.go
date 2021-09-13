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
	"unsafe"
)

func HandleUplinkNASTransport(ran *models2.AMFRan, pdu unsafe.Pointer) {
	handler2.Logger.Info("HandleUplinkNASTransport")
	if ran == nil {
		handler2.Logger.Error("[NGAP]ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		handler2.Logger.Error("[NGAP]msg is nil")
		return
	}

	aMFUENGAPID := C.getUplinkNASTransport_AMF_UE_NGAP_ID(msg)
	if aMFUENGAPID == nil {
		handler2.Logger.Error("[NGAP]AMFUENGAPID is nil")
		return
	}

	//todo: 验证对应的UE是否在AMFUE中

	rANUENGAPID := C.getUplinkNASTransport_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		handler2.Logger.Error("[NGAP]RANUENGAPID is nil")
		return
	}

	ranUE := handler2.RANUEFindbyRANUENGAPID(ran , int64(*rANUENGAPID))

	nASPDU := C.getUplinkNASTransport_NAS_PDU(msg)
	if nASPDU == nil {
		handler2.Logger.Error("[NGAP]get UplinkNASTransport NAS PDU error")
		return
	}

	handler2.Logger.Debug("只是防止未使用的变量错误" + ranUE.RRCEstalishmentCause)

	//todo: 这里需要获取各种userLocationInformation 以及 updateLocation

	//todo: 调用handleNAS函数，进行nas pdu的处理
	var procedureCode C.int = 46
	nas.HandleNAS(ranUE, unsafe.Pointer(&procedureCode), C.GoBytes(unsafe.Pointer(nASPDU.buf), C.int(nASPDU.size)))
}

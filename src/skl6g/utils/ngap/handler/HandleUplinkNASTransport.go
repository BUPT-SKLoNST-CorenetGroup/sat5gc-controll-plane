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
	"source/src/skl6g/nf_services/amf/models"
	"source/src/skl6g/nf_services/amf/namf_communication/handler"
	"unsafe"
)

func HandleUplinkNASTransport(ran *models.AMFRan, pdu unsafe.Pointer) {
	if ran == nil {
		println("err: ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		println("err: msg is nil")
		return
	}

	aMFUENGAPID := C.getUplinkNASTransport_AMF_UE_NGAP_ID(msg)
	if aMFUENGAPID == nil {
		return
	}

	//TO-DO: 验证对应的UE是否在AMFUE中

	rANUENGAPID := C.getUplinkNASTransport_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		return
	}

	ranUE := handler.RANUEFindbyRANUENGAPID(ran , int64(*rANUENGAPID))

	nASPDU := C.getUplinkNASTransport_NAS_PDU(msg)
	if nASPDU == nil {
		return
	}

	handler.Logger.Debug("只是防止未使用的变量错误" + ranUE.RRCEstalishmentCause)

	//TO-DO: 这里需要获取各种userLocationInformation 以及 updateLocation

	//TO-DO: 调用handleNAS函数，进行nas pdu的处理
}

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

	rANUENGAPID := C.getUplinkNASTransport_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		return
	}

	nASPDU := C.getUplinkNASTransport_NAS_PDU(msg)
	if nASPDU == nil {
		return
	}

	//TO-DO: 这里需要获取各种userLocationInformation 以及 updateLocation

	//TO-DO: add all stuff to AMFRAN or UECONTEXT or AMFINFO

	//TO-DO: 调用handleNAS函数，进行nas pdu的处理

}

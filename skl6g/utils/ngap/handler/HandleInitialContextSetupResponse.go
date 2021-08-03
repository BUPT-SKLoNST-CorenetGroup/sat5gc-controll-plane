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
	"unsafe"
)
//UERANSIM目前暂时只有amfuengapid和ranuengapid这两个参数，所以就只判断这两个参数
func HandleInitialContextSetupResponse(ran *models2.AMFRan, pdu unsafe.Pointer) {
	handler2.Logger.Info("[NGAP]HandleInitialContextSetupResponse")
	if ran == nil {
		handler2.Logger.Error("[NGAP]ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		handler2.Logger.Error("[NGAP]msg is nil")
		return
	}

	aMFUENGAPID := C.getInitialContextResponse_AMF_UE_NGAP_ID(msg)
	if aMFUENGAPID == nil {
		return
	}

	//TO-DO: 判断 AMFUENGAPID是不是已经在对应的amfran中，如果不在则报错。

	rANUENGAPID := C.getInitialContextResponse_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		return
	}
	ranUE := handler2.RANUEFindbyRANUENGAPID(ran, int64(*rANUENGAPID))
	if ranUE == nil {
		handler2.Logger.Error("[NGAP]InitialContextSetupResponse : Can not find the RAN UE")
		return
	}

	//TO-DO: 根据38413 8.3.1.2 和 9.2.2.2 这个response应该还可以有其他的值需要处理，例如PDU Session
	//Resource Setup Response List 或者 PDU Session Resource Failed to Setup List
	return
}

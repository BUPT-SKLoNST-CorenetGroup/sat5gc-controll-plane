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

func HandlePDUSessionResourceSetupResponse(ran *models.AMFRan, pdu unsafe.Pointer) {
	if ran == nil {
		println("err: ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		println("err: msg is nil")
		return
	}
	return
}

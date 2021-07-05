package handler

/*
#cgo LDFLAGS: -lngap
#include "../asn/NGAP-PDU.h"
#include "ngapIE.h"
#include "decode.h"
#include "encode.h"
#include "ngapMsg.h"
*/
import "C"

func HandlePDUSessionResourceSetupResponse(ran *AMFRan, msg *C.NGAP_PDU_t) {
	if ran == nil {
		println("err: ran is nil")
		return
	}

	if msg == nil {
		println("err: msg is nil")
		return
	}
	return
}

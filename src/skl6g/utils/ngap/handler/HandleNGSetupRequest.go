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
import (
 	"source/src/skl6g/nf_services/amf/models"
)


func HandleNGSetupRequest(ran *models.AMFRan, msg *C.NGAP_PDU_t) {
	if ran == nil {
		println("err: ran is nil")
		return
	}

	if msg == nil {
		println("err: msg is nil")
	}

	globalGNBIDPlmnIdentity := C.getNGSetupRequest_GlobalGNBID_PLMNIdentity(msg)
	if globalGNBIDPlmnIdentity == nil {
		println("err: globalGNB_ID_plmnIdentity is nil")
		return
	}

	globalgGNBIDGnbid := C.getNGgetNGSetupRequest_GlobalGNBID_gnbId(msg)
	if globalgGNBIDGnbid == nil {
		println("err: globalGNB_ID_gnbID is nil")
		return
	}

	rANNodeName := C.getNGSetupRequest_RANNodeName_ranNodeName(msg)
	if rANNodeName == nil {
		println("err: ranNodeName is nil")
		return
	}

	defaultPagingDRX := C.getNGSetupRequest_PagingDRX_pagingDRX(msg)
	if defaultPagingDRX == nil {
		println("err: defaultPagingDRX is nil")
		return
	}

	supportedTAList := C.getNGSetupRequest_SupportedTAList(msg)
	if supportedTAList == nil {
		println("err: supportedTAList is nil")
		return
	}
	if !addSupportTAList2Ran(ran, supportedTAList) {
		println("err: add SupportTAList to ran context failed")
	}

	//TO-DO: add all stuff to AMFRan
	ran.RanNodeName = C.GoStringN((*C.char)(rANNodeName.buf),(C.int)(rANNodeName.size))
	ran.RanID.GNbId.GNBValue = C.GoStringN((*C.char)(globalgGNBIDGnbid.buf), (C.int)(globalgGNBIDGnbid.size))
	bitLength := (int32)(globalgGNBIDGnbid.size * 8) - (int32)(globalgGNBIDGnbid.bits_unused)
	ran.RanID.GNbId.BitLength = bitLength

	//TO-DO: 根据cause(还没有)，判断是否发送对应的NGSetupFailure报文：38.412 8.7.1.4 Abnormal Conditions
	if true {
		sendNGSetupResponse(ran)
	}
}

//TO-DO: 将supportTAList加入对应的rancontext中
func addSupportTAList2Ran(ran *models.AMFRan, supportedTAList *C.SupportedTAList_t) bool {
	return true
}

//TO-DO: 发送NGSetupResponse
func sendNGSetupResponse(ran *models.AMFRan)  {
	return
}
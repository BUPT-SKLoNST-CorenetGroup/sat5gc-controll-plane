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
	"net"
)

type AMFRan struct {
	RanPresent int
	RanId      int
	Name       string
	AnType     int
	/* socket Connect*/
	Conn net.Conn
	/* Supported TA List */
	SupportedTAList []string

	/* RAN UE List */
	RanUeList []*string // RanUeNgapId as key
}

func HandleNGSetupRequest(ran *AMFRan, msg *C.NGAP_PDU_t) {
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

	//TO-DO: 根据cause，判断是否发送对应的NGSetupFailure报文：38.412 8.7.1.4 Abnormal Conditions
	if true {
		sendNGSetupResponse(ran)
	}
}

//TO-DO: 将supportTAList加入对应的rancontext中
func addSupportTAList2Ran(ran *AMFRan, supportedTAList *C.SupportedTAList_t) bool {
	return true
}

//TO-DO: 发送NGSetupResponse
func sendNGSetupResponse(ran *AMFRan)  {
	return
}
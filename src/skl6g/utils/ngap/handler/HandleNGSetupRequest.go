package handler

/*
#cgo LDFLAGS: -lngap
#include "../asn/NGAP-PDU.h"
#include "../ngapIE.h"
#include "../ngapMsg.h"
#include <stdlib.h>
*/
import "C"
import (
	"errors"
	"fmt"
	"source/src/skl6g/nf_services/amf/models"
	AMFCommHandler "source/src/skl6g/nf_services/amf/namf_communication/handler"
	"source/src/skl6g/utils/ngap/service"
	"strconv"
	"unsafe"
)

func HandleNGSetupRequest(ran *models.AMFRan, pdu unsafe.Pointer) {
	AMFCommHandler.Logger.Info("HandleNGSetupRequest")
	if ran == nil {
		AMFCommHandler.Logger.Error("[NGAP]ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		AMFCommHandler.Logger.Error("[NGAP]msg is nil")
	}

	globalGNBIDPlmnIdentity := C.getNGSetupRequest_GlobalGNBID_PLMNIdentity(msg)
	if globalGNBIDPlmnIdentity == nil {
		AMFCommHandler.Logger.Error("[NGAP]globalGNB_ID_plmnIdentity is nil")
		return
	}

	globalgGNBIDGnbid := C.getNGSetupRequest_GlobalGNBID_gnbId(msg)
	if globalgGNBIDGnbid == nil {
		AMFCommHandler.Logger.Error("[NGAP]globalGNB_ID_gnbID is nil")
		return
	}

	rANNodeName := C.getNGSetupRequest_RANNodeName_ranNodeName(msg)
	if rANNodeName == nil {
		AMFCommHandler.Logger.Error("[NGAP]ranNodeName is nil")
		return
	}

	defaultPagingDRX := C.getNGSetupRequest_PagingDRX_pagingDRX(msg)
	if defaultPagingDRX == nil {
		AMFCommHandler.Logger.Error("[NGAP]defaultPagingDRX is nil")
		return
	}

	supportedTAList := C.getNGSetupRequest_SupportedTAList(msg)
	if supportedTAList == nil {
		AMFCommHandler.Logger.Error("[NGAP]supportedTAList is nil")
		println("err: supportedTAList is nil")
		return
	}
	if !addSupportTAList2Ran(ran, supportedTAList) {
		AMFCommHandler.Logger.Error("[NGAP]add SupportTAList to ran context failed")
		return
	}

	//TO-DO: add all stuff to AMFRan, defaultPagingDRX暂时未添加
	ran.RanNodeName = C.GoStringN((*C.char)(unsafe.Pointer(rANNodeName.buf)),(C.int)(rANNodeName.size))

	ran.RanID.GNbId.GNBValue = C.GoStringN((*C.char)(unsafe.Pointer(globalgGNBIDGnbid.buf)), (C.int)(globalgGNBIDGnbid.size))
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

//发送NGSetupResponse
func sendNGSetupResponse(ran *models.AMFRan)  {
	AMFCommHandler.Logger.Error("[NGAP]send NGSetupResponse to " + ran.Conn.RemoteAddr().String())
	pdu, err := buildNGSetupResponse()
	if err != nil{
		AMFCommHandler.Logger.Error("[NGAP]build NGSetupResponse error: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}

//TO-DO: 部分从AMFcontext中获取,有时间再改
func buildNGSetupResponse() ([]byte, error) {
	var amfName string = AMFCommHandler.AMFContext.Name // "AMF"
	var plmnidentity1 [1]C.struct_ngap_PLMNIDENTITY
	plmnidentity1[0].MCC = C.CString(AMFCommHandler.AMFContext.ServedGUAMIList[0].PlmnId.Mcc)
	plmnidentity1[0].MCCLen = 3
	plmnidentity1[0].MNCLen = 2
	plmnidentity1[0].MNC = C.CString(AMFCommHandler.AMFContext.ServedGUAMIList[0].PlmnId.Mcc)

	var tempID, _ = strconv.Atoi(AMFCommHandler.AMFContext.AmfId.AmfRegionId)
	var amfRegionID = [1]C.int{C.int(tempID)}
	tempID, _ = strconv.Atoi(AMFCommHandler.AMFContext.AmfId.AmfSetId)
	var amfSetID = [1]C.int{C.int(tempID)}
	tempID, _ = strconv.Atoi(AMFCommHandler.AMFContext.AmfId.AmfRegionId)
	var amfPointerID = [1]C.int{C.int(tempID)}
	var relativeAMFCapacity C.long = C.long(AMFCommHandler.AMFContext.RelativeCapacity)

	var plmnidentity2 [1]C.struct_ngap_PLMNIDENTITY
	plmnidentity2[0].MCC = C.CString(AMFCommHandler.AMFContext.PlmnSupportList[0].PlmnId.Mcc)
	plmnidentity2[0].MCCLen = 3
	plmnidentity2[0].MNCLen = 2
	plmnidentity2[0].MNC = C.CString(AMFCommHandler.AMFContext.PlmnSupportList[0].PlmnId.Mnc)

	var plmnSupport_sliceSupportLen = [1]C.int{2}
	var nssai1 C.struct_ngap_NSSAI
	//TO-DO : int32 转换成对应的string，当时定义的有问题……
	nssai1.SST = C.CString("01")
	nssai1.SSTLen = 2
	nssai1.SD = C.CString("010203")
	nssai1.SDLen = 6

	var nssai2 C.struct_ngap_NSSAI
	nssai2.SST = C.CString("01")
	nssai2.SSTLen = 2
	nssai2.SD = C.CString("112233")
	nssai2.SDLen = 6

	var nssai = [2]C.struct_ngap_NSSAI{nssai1, nssai2}

	pdu := C.go_buildNGSetupResponse(C.CString(amfName), &plmnidentity1[0], &amfRegionID[0], &amfSetID[0],&amfPointerID[0],1, relativeAMFCapacity, &plmnidentity2[0], 1, &plmnSupport_sliceSupportLen[0], &nssai[0])
	if pdu == nil {
		return nil, errors.New("go_buildNGSetupResponse error")
	}

	var len *C.long = new(C.long)

	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), len)
	if buffer == nil {
		return nil, errors.New("encode error")
	}
	fmt.Printf("%x", C.GoBytes(unsafe.Pointer(buffer), 53))

	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(len)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil
}
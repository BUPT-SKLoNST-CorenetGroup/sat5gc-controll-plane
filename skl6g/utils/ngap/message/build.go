package message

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
	"source/skl6g/nf_services/amf/models"
	"source/skl6g/nf_services/amf/namf_communication/handler"
	"strconv"
	"unsafe"
)

//todo: 部分从AMFcontext中获取,有时间再改
func BuildNGSetupResponse() ([]byte, error) {
	var amfName string = handler.AMFContext.Name // "AMF"
	var plmnidentity1 [1]C.struct_ngap_PLMNIDENTITY
	plmnidentity1[0].MCC = C.CString(handler.AMFContext.ServedGUAMIList[0].PlmnId.Mcc)
	plmnidentity1[0].MCCLen = 3
	plmnidentity1[0].MNCLen = 2
	plmnidentity1[0].MNC = C.CString(handler.AMFContext.ServedGUAMIList[0].PlmnId.Mcc)

	var tempID, _ = strconv.Atoi(handler.AMFContext.AmfId.AmfRegionId)
	var amfRegionID = [1]C.int{C.int(tempID)}
	tempID, _ = strconv.Atoi(handler.AMFContext.AmfId.AmfSetId)
	var amfSetID = [1]C.int{C.int(tempID)}
	tempID, _ = strconv.Atoi(handler.AMFContext.AmfId.AmfRegionId)
	var amfPointerID = [1]C.int{C.int(tempID)}
	var relativeAMFCapacity C.long = C.long(handler.AMFContext.RelativeCapacity)

	var plmnidentity2 [1]C.struct_ngap_PLMNIDENTITY
	plmnidentity2[0].MCC = C.CString(handler.AMFContext.PlmnSupportList[0].PlmnId.Mcc)
	plmnidentity2[0].MCCLen = 3
	plmnidentity2[0].MNCLen = 2
	plmnidentity2[0].MNC = C.CString(handler.AMFContext.PlmnSupportList[0].PlmnId.Mnc)

	var plmnSupport_sliceSupportLen = [1]C.int{2}
	var nssai1 C.struct_ngap_NSSAI
	//todo : int32 转换成对应的string，当时定义的有问题……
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

	pdu := C.go_buildNGSetupResponse(C.CString(amfName), &plmnidentity1[0], &amfRegionID[0], &amfSetID[0], &amfPointerID[0], 1, relativeAMFCapacity, &plmnidentity2[0], 1, &plmnSupport_sliceSupportLen[0], &nssai[0])
	if pdu == nil {
		return nil, errors.New("go_buildNGSetupResponse error")
	}

	var length *C.long = new(C.long)

	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), length)
	if buffer == nil {
		return nil, errors.New("encode error")
	}
	fmt.Printf("%x", C.GoBytes(unsafe.Pointer(buffer), 53))

	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil
}

//todo 构建InitialContextSetupRequest
func BuildInitialContextSetupRequest(ue models.AMFUe, accessType models.AccessType, nasMsg []byte) ([]byte, error) {

	tmp := []byte{0x01, 0x02}
	return tmp, nil
}

// todo 构建DLNasTransport
func BuildDLNasTransport(ue *models.AMFUe,nasMsg []byte)([]byte,error){
	return nil,nil
}
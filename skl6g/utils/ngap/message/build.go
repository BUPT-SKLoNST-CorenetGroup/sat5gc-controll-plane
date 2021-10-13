package message

/*
#cgo LDFLAGS: -lngap
#include "../asn/NGAP-PDU.h"
#include "../ngapIE.h"
#include "../ngapMsg.h"
#include "../asn/OCTET_STRING.h"
#include <stdlib.h>
long ** allocLongArray(int ln) { return (long**) malloc(ln * sizeof(long*)); }
uint8_t ** allocUint8Array(int ln) { return (uint8_t**) malloc(ln * sizeof(uint8_t*)); }

*/
import "C"
import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"source/skl6g/nf_services/amf/models"
	"source/skl6g/nf_services/amf/namf_communication/handler"
	"strconv"
	"strings"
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
	//fmt.Printf("%x", C.GoBytes(unsafe.Pointer(buffer), 53))

	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil
}

//todo 构建InitialContextSetupRequest
func BuildInitialContextSetupRequest(ue *models.AMFUe, accessType models.AccessType, nasMsg []byte) ([]byte, error) {
	var amfUeNgapId C.long = C.long(ue.AmfUeNgapId)
	var ranUeNgapId C.ulong = C.ulong(ue.RanUeNgapId)

	var guami_plmnidentity C.ngap_PLMNIDENTITY
	guami_plmnidentity.MCC = C.CString(handler.AMFContext.ServedGUAMIList[0].PlmnId.Mcc)
	guami_plmnidentity.MCCLen = 3
	guami_plmnidentity.MNC = C.CString(handler.AMFContext.ServedGUAMIList[0].PlmnId.Mnc)
	guami_plmnidentity.MNCLen = 2

	tmpAmfRegionID, _ := strconv.Atoi(handler.AMFContext.AmfId.AmfRegionId)
	tmpAmfSetID, _ := strconv.Atoi(handler.AMFContext.AmfId.AmfSetId)
	tmpAmfPointer, _ := strconv.Atoi(handler.AMFContext.AmfId.AmfPointer)
	var guami_amfRegionID C.int = C.int(tmpAmfRegionID)
	var guami_amfSetID C.int = C.int(tmpAmfSetID)
	var guami_amfPointer C.int = C.int(tmpAmfPointer)

	//todo 这里应该从AMFcontext中获取,目前只获取第一个
	amfAllowedNssai := handler.AMFContext.AllowedNssai[0]

	var nssai1 C.struct_ngap_NSSAI
	//todo : int32 转换成对应的string，当时定义的有问题……
	tmpSST := strconv.Itoa(int(amfAllowedNssai.Sst))
	if len(tmpSST) == 1 {
		tmpSST = "0" + tmpSST
	}
	nssai1.SST = C.CString(tmpSST)
	nssai1.SSTLen = 2
	nssai1.SD = C.CString(amfAllowedNssai.Sd)
	nssai1.SDLen = 6
	var allowedNssai = [1]C.struct_ngap_NSSAI{nssai1}
	var allowedNssaiLen C.int = 1

	//todo 从ue.context中获取
	var NEA1 C.int = 0
	var NEA2 C.int = 0
	var NEA3 C.int = 0
	var NIA1 C.int = 0
	var NIA2 C.int = 0
	var NIA3 C.int = 0
	var EEA1 C.int = 0
	var EEA2 C.int = 0
	var EEA3 C.int = 0
	var EIA1 C.int = 0
	var EIA2 C.int = 0
	var EIA3 C.int = 0

	//todo 暂时是定死的，但是不能定死
	var securityKey = [32]C.uint8_t{0xb1, 0xbc, 0x97, 0xf5, 0x7f, 0x6e, 0x5e, 0xb4, 0x0a, 0xef, 0x75, 0x2c, 0xf3, 0x48, 0xd5,
		0x4f, 0x3d, 0xca, 0x4b, 0x35, 0xa1, 0x51, 0xbc, 0xfc, 0x34, 0x1c, 0x05, 0x44, 0xa0, 0xad,
		0x95, 0xc7}

	//id-MobilityRestrictionList
	//todo 不能定死
	var plmnIdentity C.struct_ngap_PLMNIDENTITY
	if accessType == models.G3PP_ACCESS {
		plmnIdentity.MCC = C.CString("208")
		plmnIdentity.MCCLen = 3
		plmnIdentity.MNC = C.CString("93")
		plmnIdentity.MNCLen = 2
	}

	//masked IMEISV TS 38 413 9.3.1.54; TS 23 003 6.2; TS 23 501 5.9.3
	//todo 其实不是标准中必须的
	var maskedIMEISV C.uint64_t
	if ue.Pei != "" && strings.HasPrefix(ue.Pei, "imeisv") {
		imeisv := strings.TrimPrefix(ue.Pei, "imeisv-")
		imeisvHEX, err := hex.DecodeString(imeisv)
		if err != nil {
			handler.Logger.Error("[NGAP]decode IMEISV error")
		}
		buf := bytes.NewBuffer(imeisvHEX)
		var tmp uint64
		_ = binary.Read(buf, binary.BigEndian, &tmp)
		maskedIMEISV = C.uint64_t(tmp)
	}

	//nas pdu
	var nasPdu *C.char = (*C.char)(C.CBytes(nasMsg))

	pdu := C.go_buildInitialContextSetupRequest(amfUeNgapId,
		ranUeNgapId,
		guami_plmnidentity, guami_amfRegionID, guami_amfSetID, guami_amfPointer,
		&allowedNssai[0], allowedNssaiLen,
		NEA1, NEA2, NEA3, NIA1, NIA2, NIA3,
		EEA1, EEA2, EEA3, EIA1, EIA2, EIA3,
		&securityKey[0],
		plmnIdentity,
		maskedIMEISV,
		nasPdu, C.int(len(nasMsg)))
	if pdu == nil {
		return nil, errors.New("go_buildInitialContextSetupRequest error")
	}

	var length *C.long = new(C.long)

	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), length)
	if buffer == nil {
		return nil, errors.New("encode error")
	}
	//fmt.Printf("%x\n", C.GoBytes(unsafe.Pointer(buffer), C.int(*length)))
	//
	//fmt.Printf("%x", C.GoBytes(unsafe.Pointer(nasPdu), C.int(len(nasMsg))))

	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil

	//tmp := []byte{0x01, 0x02}
	//return tmp, nil
}

//DownLink Nas Transport
func BuildDownLinkNasTransport(ue *models.AMFUe, nasMsg []byte) ([]byte, error) {
	var amfUeNgapId C.long = C.long(ue.AmfUeNgapId)
	var ranUeNgapId C.ulong = C.ulong(ue.RanUeNgapId)
	//nas pdu
	var nasPdu *C.char = (*C.char)(C.CBytes(nasMsg))
	pdu := C.go_buildDownlinkNASTransport(amfUeNgapId,
		ranUeNgapId,
		nasPdu, C.int(len(nasMsg)))
	if pdu == nil {
		return nil, errors.New("go_buildDownlinkNASTransport error")
	}

	var length *C.long = new(C.long)
	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), length)
	if buffer == nil {
		return nil, errors.New("encode error")
	}
	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil
}

// todo 构建PDUSessionResourceSetupRequest
func BuildPDUSessionResourceSetupRequest(ue *models.AMFUe, nasMsg []byte) ([]byte, error) {
	fmt.Println("I am in BuildPDUSessionResourceSetupRequest")
	var result *C.OCTET_STRING_t
	result = (*C.OCTET_STRING_t)(unsafe.Pointer(C.calloc(1, C.sizeof_OCTET_STRING_t)))
	var transportLayerAddress = [4]C.uint8_t{0x7f, 0x00, 0x00, 0x08} //const
	var gtpTEID = [4]C.uint8_t{0, 0, 0, 1}

	var pduSesssionType C.PDUSessionType_t = 0
	var qosFlowIdentifier [1]C.QosFlowIdentifier_t
	qosFlowIdentifier[0] = 0
	var fiveQi [1]C.FiveQI_t
	fiveQi[0] = 9
	var priorityLevelArp [1]C.PriorityLevelARP_t
	priorityLevelArp[0] = 15
	var preEmptionCapability [1]C.Pre_emptionCapability_t
	preEmptionCapability[0] = 0
	var preEmptionVulnerability [1]C.Pre_emptionVulnerability_t
	preEmptionVulnerability[0] = 0
	if C.buildPDUSessionResourceSetupRequestTransfer(result, &transportLayerAddress[0], &gtpTEID[0], pduSesssionType,
		&qosFlowIdentifier[0], &fiveQi[0], &priorityLevelArp[0], &preEmptionCapability[0], &preEmptionVulnerability[0], 1) < 0 {
		fmt.Println("error")
	}

	var amfUeNgapId C.long = 1
	var ranUeNgapId C.ulong = 1
	var pduSessionId [1]C.long
	pduSessionId[0] = 1
	pDUSessionNAS_PDU := [1]*C.char{} //const
	pDUSessionNAS_PDU[0] = (*C.char)(C.CBytes(nasMsg))
	var nasLen [1]C.int
	nasLen[0] = C.int(len(nasMsg))
	var nssai1 *C.struct_ngap_NSSAI
	nssai1 = (*C.struct_ngap_NSSAI)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_ngap_NSSAI)))
	nssai1.SST = C.CString("01")
	nssai1.SSTLen = 2
	nssai1.SD = C.CString("010203")
	nssai1.SDLen = 6
	var snssai [1]C.struct_ngap_NSSAI
	snssai[0] = *nssai1
	var array_transportLayerAddress = C.allocUint8Array(1)
	*array_transportLayerAddress = &transportLayerAddress[0]
	//var array_gtpTEID [1]*C.uint8_t
	var array_gtpTEID = C.allocUint8Array(1)
	*array_gtpTEID = &gtpTEID[0]
	var array_pduSessionType [1]C.long
	array_pduSessionType[0] = pduSesssionType
	//var array_qosFlowIdentifier [1]*C.long
	var array_qosFlowIdentifier = C.allocLongArray(1)
	*array_qosFlowIdentifier = &qosFlowIdentifier[0]
	//var array_fiveQI [1]*C.long
	var array_fiveQI = C.allocLongArray(1)
	*array_fiveQI = &fiveQi[0]
	//var array_priorityLevelArp [1]*C.long
	var array_priorityLevelArp = C.allocLongArray(1)
	*array_priorityLevelArp = &priorityLevelArp[0]
	//var array_preEmptionCapability [1]*C.long
	var array_preEmptionCapability = C.allocLongArray(1)
	*array_preEmptionCapability = &preEmptionCapability[0]
	//var array_preEmptionVulnerability [1]*C.long
	var array_preEmptionVulnerability = C.allocLongArray(1)
	*array_preEmptionVulnerability = &preEmptionVulnerability[0]
	var qosFlowSetupRequestLen C.int = 1
	var array_qosFlowSetupRequestLen [1]C.int
	array_qosFlowSetupRequestLen[0] = qosFlowSetupRequestLen

	pdu := C.go_buildPDUSessionResourceSetupRequest(amfUeNgapId, ranUeNgapId, &pduSessionId[0], &pDUSessionNAS_PDU[0], &nasLen[0],
		&snssai[0], array_transportLayerAddress, array_gtpTEID,
		&array_pduSessionType[0], array_qosFlowIdentifier, array_fiveQI,
		array_priorityLevelArp, array_preEmptionCapability,
		array_preEmptionVulnerability, &array_qosFlowSetupRequestLen[0], 1)
	if pdu == nil {
		return nil, errors.New("go_buildPDUSessionResourceSetupRequest error")
	}

	var length *C.long = new(C.long)

	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), length)
	if buffer == nil {
		return nil, errors.New("encode error")
	}
	//fmt.Printf("%x", C.GoBytes(unsafe.Pointer(buffer), 53))

	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil

	//tmp := []byte{0x01, 0x02}
	//return tmp, nil
}

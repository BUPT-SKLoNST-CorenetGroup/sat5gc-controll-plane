package main

/*
#cgo LDFLAGS: -lngap
#include "decode.h"
#include "ngapIE.h"
#include "ngapMsg.h"
#include "encode.h"
#include "./asn/NGAP-PDU.h"
*/
import "C"
import (
    "fmt"
    "unsafe"
)

func main() {
	//msg := []byte("00150044000004001b00090002f8395000000001005240170a00554552414e53494d2d676e622d3230382d39332d310066001000000000010002f839000010080102030015400140")
	//Dispatch(nil, msg)
    testBuildNGSetupRequet()
    
	return
}

func testBuildPDUSessionResourceSetupRequest()  {
    
}

func testBuildNGSetupRequet() {
    var amfName string = "AMF"
    var plmnidentity1 [1]C.struct_ngap_PLMNIDENTITY
    plmnidentity1[0].MCC = C.CString("208")
    plmnidentity1[0].MCCLen = 3
    plmnidentity1[0].MNCLen = 2
    plmnidentity1[0].MNC = C.CString("93")
    var amfRegionID = [1]C.int{202}
    var amfSetID = [1]C.int{1016}
    var amfPointerID = [1]C.int{0}
    var relativeAMFCapacity C.long = 255

    var plmnidentity2 [1]C.struct_ngap_PLMNIDENTITY
    plmnidentity2[0].MCC = C.CString("208")
    plmnidentity2[0].MCCLen = 3
    plmnidentity2[0].MNCLen = 2
    plmnidentity2[0].MNC = C.CString("93")

    var plmnSupport_sliceSupportLen = [1]C.int{2}
    var nssai1 C.struct_ngap_NSSAI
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

    test := C.go_buildNGSetupResponse(C.CString(amfName), &plmnidentity1[0], &amfRegionID[0], &amfSetID[0],&amfPointerID[0],1, relativeAMFCapacity, &plmnidentity2[0], 1, &plmnSupport_sliceSupportLen[0], &nssai[0])

    buffer := C.Encode(C.asn_DEF_NGAP_PDU, unsafe.Pointer(test))

    fmt.Printf("%x", C.GoBytes(unsafe.Pointer(buffer), 53))
    return 
}

//NGAP_PDU_t * test_go_buildNGSetupResponse() {
//    const char* amfName = "AMF";
//    ngap_PLMNIDENTITY plmnidentity1[1];
//    plmnidentity1[0].MCC = "208";
//    plmnidentity1[0].MCCLen = 3;
//    plmnidentity1[0].MNCLen = 2;
//    plmnidentity1[0].MNC = "93";
//    int amfRegionID[1] = {202};
//    int amfSetID[1] = {1016};
//    int amfPointerID[1] = {0};
//    long relativeAMFCapacity = 255;
//
//    ngap_PLMNIDENTITY plmnidentity2[1];
//    plmnidentity2[0].MCC = "208";
//    plmnidentity2[0].MCCLen = 3;
//    plmnidentity2[0].MNCLen = 2;
//    plmnidentity2[0].MNC = "93";
//
//    int plmnSupport_sliceSupportLen[1] = {2};
//    ngap_NSSAI nssai1  = {.SST = "01", .SSTLen = 2, .SD = "010203", .SDLen = 6};
//    ngap_NSSAI nssai2  = {.SST = "01", .SSTLen = 2, .SD = "112233", .SDLen = 6};
//    ngap_NSSAI nssai[2] = {nssai1, nssai2};
//
//    NGAP_PDU_t * test;
//    test = go_buildNGSetupResponse(amfName,
//                                   plmnidentity1, amfRegionID, amfSetID,amfPointerID,1,
//                                   relativeAMFCapacity,
//                                   plmnidentity2, 1, plmnSupport_sliceSupportLen, nssai);
//    return test;
//}
package main

/*
#cgo LDFLAGS: -lngap
#include "decode.h"
#include "ngapIE.h"
#include "./asn/NGAP-PDU.h"
*/
import "C"
import (
	//"encoding/hex"
	"encoding/hex"
	"net"
	"ngap/handler"
	"reflect"
	"unsafe"
)

func Dispatch(conn net.Conn, msg []byte) {

	//这里应该有操作通过获取amf的信息从而获取并添加ran的信息
	//包括通过Conn，搜索到对应的RAN信息

	if len(msg) == 0 {
		//结束连接
		return
	}

	hexMsg, _ := hex.DecodeString(string(msg))
	data := (*reflect.SliceHeader)(unsafe.Pointer(&hexMsg)).Data
	pduPresent := C.getPduPresent((*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(hexMsg)))

	switch pduPresent {
	case 0: // NGAP_PDU_Present_InitiatingMessage
		procedureCode := C.getInitiatingMessageProcedureCode((*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(hexMsg)))
		switch procedureCode {
		case ProcedureCodeNGSetup:
			handler.HandleNGSetupRequest(msg)
		case ProcedureCodeInitialUEMessage:
			handler.HandleInitialUEMessage(msg)
		case ProcedureCodeUplinkNASTransport:
			handler.HandleUplinkNASTransport(msg)
		}
	case 1: //NGAP_PDU_Present_SuccessfulOutcome
		procedureCode := C.getSuccessfulOutcomeProcedureCode((*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(hexMsg)))
		switch procedureCode {
		case ProcedureCodeInitialContextSetup:
			handler.HandleInitialContextSetupResponse(msg)
		case ProcedureCodePDUSessionResourceSetup:
			handler.HandlePDUSessionResourceSetupResponse(msg)
		}
	}

}

//hexMsg, _ := hex.DecodeString(string(msg))
//data := (*reflect.SliceHeader)(unsafe.Pointer(&hexMsg)).Data
////NGAP_PDU_t * pdu = decode(&asn_DEF_NGAP_PDU, buffer, len);
//testpdu := C.decode(&C.asn_DEF_NGAP_PDU, (*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(hexMsg)))
//test := C.getNGSetupRequest_GlobalGNBID_gnbIdtest((*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(hexMsg)), testpdu)
//
//fmt.Printf("%s", C.GoString((*C.char)(unsafe.Pointer(test.buf))))
//fmt.Printf("%d", test.size)

// func Dispath(conn net.Conn, msg []byte) {
//
// 	//这里应该有操作通过获取amf的信息从而获取并添加ran的信息
//
// 	if len(msg) == 0 {
// 		//结束连接
// 		return
// 	}
// 	hexMsg, _ := hex.DecodeString(string(msg))
// 	data := (*reflect.SliceHeader)(unsafe.Pointer(&hexMsg)).Data
//
// 	procedureCode := C.getProcedureCode((*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(hexMsg)))
// 	println(procedureCode)
// }

/* 参考C代码
#include <stdio.h>
void test(unsigned char* b)
{ printf("fetch: %s\n", b);
b[0] = 'b';
 b[1] = 'a';
  b[2] = 'r';
  } */
//import "C" import ( "fmt" "reflect" "unsafe" )
//func main()
//{
//buf := []byte("foo")
//fmt.Printf("original: %s\n", buf)
//data := (*reflect.SliceHeader)(unsafe.Pointer(&buf)).Data
//C.test((*C.uchar)(unsafe.Pointer(data)))
//fmt.Printf("result: %s\n", buf)
//}

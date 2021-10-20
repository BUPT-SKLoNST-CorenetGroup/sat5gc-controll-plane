package ngap

/*
#cgo LDFLAGS: -lngap
#include "decode.h"
#include "ngapIE.h"
#include "asn/NGAP-PDU.h"
#include "asn/per_decoder.h"
#include "asn/asn_codecs.h"
#include "asn/asn_application.h"
*/
import "C"
import (
	"net"
	"reflect"
	models2 "source/skl6g/nf_services/amf/models"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	handler3 "source/skl6g/utils/ngap/handler"
	"unsafe"
)

func Dispatch(conn net.Conn, msg []byte) {

	//这里应该有操作通过获取amf的信息从而获取并添加ran的信息
	//包括通过Conn，搜索到对应的RAN信息
	var ran *models2.AMFRan

	ran, included := findAMFRanByConn(conn)
	if !included {
		//建立一个新的ran并加入AMFContext中
		ran := models2.AMFRan{RanID: &models2.GlobalRanNodeId{}, RANUe: make(map[int64]*models2.AMFUe)}
		ran.Conn = conn
		handler2.AMFContext.Ran[conn] = &ran
	}
	ran = handler2.AMFContext.Ran[conn]
	if len(msg) == 0 {
		//结束连接
		return
	}

	//固定测试的时候需要hex.DecodeString，不知道实际的时候需不需要
	//hexMsg, _ := hex.DecodeString(string(msg))
	data := (*reflect.SliceHeader)(unsafe.Pointer(&msg)).Data
	pdu := C.decode(&C.asn_DEF_NGAP_PDU, (*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(msg)))

	pduPresent := C.getPduPresent(pdu)

	//pduPresent := C.getPduPresent((*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(hexMsg)))

	switch pduPresent {
	case 1: // NGAP_PDU_Present_InitiatingMessage
		procedureCode := C.getInitiatingMessageProcedureCode(pdu)
		switch procedureCode {
		case ProcedureCodeNGSetup:
			handler3.HandleNGSetupRequest(ran, (unsafe.Pointer(pdu)))
		case ProcedureCodeInitialUEMessage:
			handler3.HandleInitialUEMessage(ran, (unsafe.Pointer(pdu)))
		case ProcedureCodeUplinkNASTransport:
			handler3.HandleUplinkNASTransport(ran, (unsafe.Pointer(pdu)))
		}
	case 2: //NGAP_PDU_Present_SuccessfulOutcome
		procedureCode := C.getSuccessfulOutcomeProcedureCode(pdu)
		//procedureCode := C.getSuccessfulOutcomeProcedureCode((*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(hexMsg)))
		switch procedureCode {
		case ProcedureCodeInitialContextSetup:
			handler3.HandleInitialContextSetupResponse(ran, (unsafe.Pointer(pdu)))
		case ProcedureCodePDUSessionResourceSetup:
			handler3.HandlePDUSessionResourceSetupResponse(ran, (unsafe.Pointer(pdu)))
		}
	}
	C.FreeNGAPPDU(C.asn_DEF_NGAP_PDU, pdu)
}

func findAMFRanByConn(conn net.Conn) (*models2.AMFRan, bool) {
	if result, included := handler2.AMFContext.Ran[conn]; included  {
		return result, true
	}
	return nil, false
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

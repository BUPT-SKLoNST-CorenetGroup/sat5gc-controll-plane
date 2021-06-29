package main

/*
#cgo LDFLAGS: -lngap
#include "decode.h"
#include "./asn/NGAP-PDU.h"
*/
import "C"

import (
	"net"
	"reflect"
	"unsafe"
)

func Dispath(conn net.Conn, msg []byte) {

	//这里应该有操作通过获取amf的信息从而获取并添加ran的信息

	if len(msg) == 0 {
		//结束连接
		return
	}
	data := (*reflect.SliceHeader)(unsafe.Pointer(&msg)).Data
	pdu := C.decode(&C.asn_DEF_NGAP_PDU, (*C.uchar)(unsafe.Pointer(data)), len(msg))
	if pdu != nil {
		//NGAP decode error
		return
	}

}

/* C代码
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

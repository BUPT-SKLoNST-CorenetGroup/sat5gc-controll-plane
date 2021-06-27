package ngap

/*
#include"./asn/"
*/
import "C"

import "net"

func Dispath(conn net.Conn, msg []byte) {

	//这里应该有操作通过获取amf的信息从而获取并添加ran的信息

	if len(msg) == 0 {
		//结束连接
		return
	}

}

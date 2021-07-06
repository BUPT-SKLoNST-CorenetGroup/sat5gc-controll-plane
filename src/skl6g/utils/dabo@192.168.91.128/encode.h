#pragma once

#include <asn_application.h>
#include <stdint-gcc.h>


//功能：使用aper编码对ngap pdu消息进行编码
//返回值：成功为1，否则返回0
//参数：desc，NGAP_PDU_t pdu，buffer(未分配内存)
uint8_t *Encode(const asn_TYPE_descriptor_t desc, void *pdu);

#pragma once

#include <asn_application.h>


//功能：使用aper编码对ngap pdu消息进行编码
//返回值：成功为true，否则false
//参数：desc，NGAP_PDU_t pdu，buffer(未分配内存)
bool Encode(const asn_TYPE_descriptor_t desc, void* pdu, uint8_t* buffer);

#pragma once

#include <asn_application.h>


//功能：使用PER编码构建ngap消息
//返回值：如果编码成功返回true，ngap消息存放在buffer中.否则false.
//参数：类型描述符，ngap的pdu，buffer(未申请内存)
bool Encode(const asn_TYPE_descriptor_t desc, void* pdu, uint8_t* buffer);

#pragma once

#include <asn_application.h>
#include <stdint-gcc.h>


//功能：使用aper编码对pdu消息进行编码
//返回值：成功返回buffer，否则为null
//参数：desc，pdu，
uint8_t *Encode(const asn_TYPE_descriptor_t desc, void *pdu);

//功能：使用aper编码对pdu消息进行编码
//返回值：成功返回buffer，否则为null
//参数：desc，pdu，len（需要已经分配内存）
uint8_t  *EncodeWithLen(const asn_TYPE_descriptor_t desc, void *pdu, ssize_t * len);

#pragma once
#include <string.h>
#include <OCTET_STRING.h>
#include <BIT_STRING.h>
#include <INTEGER.h>


void setOctetString(OCTET_STRING_t* result, const char* buf);

void setBitString(BIT_STRING_t* result, const char* buf);

OCTET_STRING_t * setPlmnIdentity(const char* MCC, size_t MCCLen, const char* MNC, size_t MNCLen);

BIT_STRING_t  * setAmfRegionID(int amfRegionID);

BIT_STRING_t * setAmfSetID(int amfSetID);

BIT_STRING_t * setAmfPointer(int amfPointer);

//sst长度一定是6位，例如“010203”,每两位代表一个octet（十六进制表示）
OCTET_STRING_t * setSST(const char* sst, int sstLen);

//sst长度一定是2位，例如“01”,每两位代表一个octet（十六进制表示）
OCTET_STRING_t * setSd(const char* sd, int sdLen);
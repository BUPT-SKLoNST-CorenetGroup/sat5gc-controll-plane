#pragma once
#include <string.h>
#include <OCTET_STRING.h>
#include <BIT_STRING.h>
#include <INTEGER.h>

void setOctetString(OCTET_STRING_t* result, const char* buf);

void setBitString(BIT_STRING_t* result, const char* buf);

int setPlmnIdentity(OCTET_STRING_t *result, const char *MCC, size_t MCCLen, const char *MNC, size_t MNCLen);

int setAmfRegionID(BIT_STRING_t *result, int amfRegionID);

int setAmfSetID(BIT_STRING_t *result, int amfSetID);

int setAmfPointer(BIT_STRING_t *result, int amfPointer);

//sd长度一定是6位，例如“010203”,每两位代表一个octet（十六进制表示）
int setSd(OCTET_STRING_t *result, const char *sd, int sdLen);

//sst长度一定是2位，例如“01”,每两位代表一个octet（十六进制表示）
int setSst(OCTET_STRING_t *result, const char *sd, int sdLen);

int long2INTEGER_t(INTEGER_t * result, int64_t value);
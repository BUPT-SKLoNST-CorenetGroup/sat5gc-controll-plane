#pragma once
#include <string.h>
#include <OCTET_STRING.h>
#include <BIT_STRING.h>
#include <INTEGER.h>


void setOctetString(OCTET_STRING_t* result, const char* buf);

void setBitString(BIT_STRING_t* result, const char* buf);

OCTET_STRING_t * PlmnIdentity2OctetString(const char* MCC, size_t MCCLen, const char* MNC, size_t MNCLen);

BIT_STRING_t  * setAmfRegionID(int amfRegionID);

BIT_STRING_t * setAmfSetID(int amfSetID);

BIT_STRING_t * setAmfPointer(int amfPointer) {

}
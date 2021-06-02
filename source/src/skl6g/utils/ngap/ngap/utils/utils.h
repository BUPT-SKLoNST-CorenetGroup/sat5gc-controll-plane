#pragma once
#include <string.h>
#include <OCTET_STRING.h>
#include <BIT_STRING.h>
#include <INTEGER.h>


void setOctetString(OCTET_STRING_t* result, const char* buf);

void setBitString(BIT_STRING_t* result, const char* buf);

#pragma once

#include <string.h>
#include <OCTET_STRING.h>
#include <BIT_STRING.h>
#include <INTEGER.h>

void setOctetString(OCTET_STRING_t *result, const char *buf, int len);

void setBitString(BIT_STRING_t *result, const char *buf);

int setPlmnIdentity(OCTET_STRING_t *result, const char *MCC, size_t MCCLen, const char *MNC, size_t MNCLen);

int setAmfRegionID(BIT_STRING_t *result, int amfRegionID);

int setAmfSetID(BIT_STRING_t *result, int amfSetID);

int setAmfPointer(BIT_STRING_t *result, int amfPointer);

//sd长度一定是6位，例如“010203”,每两位代表一个octet（十六进制表示）
int setSd(OCTET_STRING_t *result, const char *sd, int sdLen);

//sst长度一定是2位，例如“01”,每两位代表一个octet（十六进制表示）
int setSst(OCTET_STRING_t *result, const char *sst, int sdLen);

int long2INTEGER_t(INTEGER_t *result, int64_t value);

int setNREncryptionAlgorithms(BIT_STRING_t *result, int NEA1, int NEA2, int NEA3);

int setNRIntegrityProtectionAlgorithms(BIT_STRING_t *result, int NIA1, int NIA2, int NIA3);

int setEUTRAEncryptionAlgorithms(BIT_STRING_t *result, int EEA1, int EEA2, int EEA3);

int setEUTRAIntegrityProtectionAlgorithms(BIT_STRING_t *result, int EIA1, int EIA2, int EIA3);

int setMaskedIMEISV(BIT_STRING_t *result, uint64_t MaskedIMEISV);

//security[]数组一共256位，即长度固定为32，如果数组长度大于32，默认只读取前32个uint8
int setSecurityKey(BIT_STRING_t *result, uint8_t securitykey[]);

//ipv4的数组一定是长度为4的
int ipv42BIT_STRING_t(BIT_STRING_t* result, const uint8_t * ipv4);


#include "utils.h"


void setOctetString(OCTET_STRING_t *result, const char *buf) {
    if(OCTET_STRING_fromBuf(result, buf, -1) != 0) {
        fprintf(stderr, "OCTET_STRING_fromBuf 构造错误");
    }
}

void setBitString(BIT_STRING_t *result, const char *buf) {
    if(result->buf != NULL) {
        free(result->buf);
    }
    ssize_t len = strlen(buf);
    result->buf = (uint8_t*) calloc(strlen(buf), 1);
    memcpy(result->buf, buf, strlen(buf));
    result->size = strlen(buf);
    result->bits_unused = 0;
}

OCTET_STRING_t *PlmnIdentity2OctetString(const char *MCC, size_t MCCLen, const char *MNC, size_t MNCLen) {
    OCTET_STRING_t * plmnIdentity;
    int i = 0;
    int mnc[3] = {0,0,0};
    int mcc[3] = {0,0,0};
    uint8_t octet1 = 0;
    uint8_t octet2 = 0;
    uint8_t octet3 = 0;
    for(int i = 0; i < MNCLen; i++) {
        mnc[i] = (int)(MNC[i] - '0');
    }
    for(int i = 0; i < MCCLen; i++) {
        mcc[i] = (int)(MCC[i] - '0');
    }
    if(MNCLen == 3) {
        octet1 = mcc[0];
        octet1 = mcc[1] << 4 | octet1;
        octet2 = mcc[2];
        octet2 = mnc[0] << 4 | octet2;
        octet3 = mnc[1];
        octet3 = mnc[2] << 4 | octet3;
    }
    else if(MNCLen == 2){
        octet1 = mcc[0];
        octet1 = mcc[1] << 4 | octet1;
        octet2 = mcc[2];
        octet2 = 15 << 4 | octet2;
        octet3 = mnc[0];
        octet3 = mnc[1] << 4 | octet3;
    }
    else {
        fprintf(stderr, "错误的MNC");
    }
    uint8_t buffer[3] = {octet1, octet2, octet3};
    plmnIdentity = (OCTET_STRING_t*) calloc(1, sizeof(OCTET_STRING_t));
    if(OCTET_STRING_fromBuf(plmnIdentity, buffer, 3) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf失败");
    }
    return plmnIdentity;
}

BIT_STRING_t *setAmfRegionID(int amfRegionID) {
    BIT_STRING_t * result;
    result = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    result->buf = (uint8_t*) calloc(1, sizeof(uint8_t));
    result->buf[0] = result->buf[0] | amfRegionID;
    result->size = 1;
    result->bits_unused = 0;
    return  result;
}

BIT_STRING_t *setAmfSetID(int amfSetID) {
    BIT_STRING_t * result;
    result = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    result->buf = (uint8_t*) calloc(2, sizeof(uint8_t));
    result->buf[0] = result->buf[0] | (amfSetID >> 2);
    result->buf[1] = (result->buf[1] | (amfSetID & 3)) << 6;
    result->size = 2;
    result->bits_unused = 6;
    return  result;
}


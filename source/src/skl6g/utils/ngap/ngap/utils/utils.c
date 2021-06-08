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

int setPlmnIdentity(OCTET_STRING_t *result, const char *MCC, size_t MCCLen, const char *MNC, size_t MNCLen) {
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
    if(OCTET_STRING_fromBuf(result, buffer, 3) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf失败");
    }
    return 1;
}

int setAmfRegionID(BIT_STRING_t *result, int amfRegionID) {
    result->buf = (uint8_t*) calloc(1, sizeof(uint8_t));
    result->buf[0] = result->buf[0] | amfRegionID;
    result->size = 1;
    result->bits_unused = 0;
    return 1;
}

int setAmfSetID(BIT_STRING_t *result, int amfSetID) {
    result->buf = (uint8_t*) calloc(2, sizeof(uint8_t));
    result->buf[0] = result->buf[0] | (amfSetID >> 2);
    result->buf[1] = (result->buf[1] | (amfSetID & 3)) << 6;
    result->size = 2;
    result->bits_unused = 6;
    return  1;
}

int setAmfPointer(BIT_STRING_t *result, int amfPointer) {
    result->buf = (uint8_t*) calloc(1, sizeof(uint8_t));
    result->buf[0] = (result->buf[0] | amfPointer) << 2;
    result->size = 1;
    result->bits_unused = 2;
    return  1;
}

int setSd(OCTET_STRING_t *result, const char *sd, int sdLen) {
    if(sdLen != 6) {
        fprintf(stderr, "sd长度错误，应为6");
    }
    uint8_t octet1 = 0;
    uint8_t octet2 = 0;
    uint8_t octet3 = 0;
    int tempSst[6];
    for(int i = 0; i < sdLen; i++) {
        if(sd[i] >= 'a' && sd[i] <= 'f') {
            tempSst[i] = sd[i] - 'a' + 10;
        }
        else if(sd[i] >= 'A' && sd[i] <= 'F') {
            tempSst[i] = sd[i] - 'A' + 10;
        }
        else if(sd[i] >= '0' && sd[i] <= '9') {
            tempSst[i] = sd[i] - '0';
        }
        else {
            fprintf(stderr, "错误的sd输入");
        }
    }
    octet1 = (tempSst[0] | octet1) << 4;
    octet1 = octet1 | tempSst[1];
    octet2 = (tempSst[2] | octet2) << 4;
    octet2 = octet2 | tempSst[3];
    octet3 = (tempSst[4] | octet3) << 4;
    octet3 = octet3 | tempSst[5];
    uint8_t buffer[3] = {octet1, octet2, octet3};
    if(OCTET_STRING_fromBuf(result, buffer, 3) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf失败");
    }
    return 1;
}

int setSst(OCTET_STRING_t *result, const char *sd, int sdLen) {
    if(sdLen != 2) {
        fprintf(stderr, "sst长度错误，应为2");
    }
    uint8_t octet1 = 0;
    int tempSd[2];
    for(int i = 0; i < sdLen; i++) {
        if(sd[i] >= 'a' && sd[i] <= 'f') {
            tempSd[i] = sd[i] - 'a' + 10;
        }
        else if(sd[i] >= 'A' && sd[i] <= 'F') {
            tempSd[i] = sd[i] - 'A' + 10;
        }
        else if(sd[i] >= '0' && sd[i] <= '9') {
            tempSd[i] = sd[i] - '0';
        }
        else {
            fprintf(stderr, "错误的sst输入");
        }
    }
    octet1 = (tempSd[0] | octet1) << 4;
    octet1 = octet1 | tempSd[1];
    if(OCTET_STRING_fromBuf(result, &octet1, 1) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf失败");
    }
    return 2;
}

int long2INTEGER_t(INTEGER_t *result, int64_t value) {
    if(asn_long2INTEGER(result, value) != 0) {
        if(result->buf != NULL) {
            free(result->buf);
            result->buf = NULL;
        }
        result->size = 0;
    }
}


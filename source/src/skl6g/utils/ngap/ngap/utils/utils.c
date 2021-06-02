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

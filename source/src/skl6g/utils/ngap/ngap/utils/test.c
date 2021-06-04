//
// Created by accel on 2021/6/5.
//
#include "test.h"

void testBuildPlmnIdentity() {
    OCTET_STRING_t * testplmnIdentity;
    const char * mcc = "208";
    const char * mnc = "93";
    testplmnIdentity = PlmnIdentity2OctetString(mcc, 3, mnc, 2);

//    setbuf(stdout, 0);
    printf("%x %x %x", *testplmnIdentity->buf, *(testplmnIdentity->buf + 1), *(testplmnIdentity->buf+2));
    fflush(stdout);
}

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

void testSetAmfRegionID() {
    BIT_STRING_t *test;
    test = setAmfRegionID(202);
    printf("%x", *test->buf);
    fflush(stdout);
}

void testSetAmfSetID() {
    BIT_STRING_t * test;
    test = setAmfSetID(1016);
    printf("%x %x", *test->buf, *(test->buf+1));
    fflush(stdout);
}

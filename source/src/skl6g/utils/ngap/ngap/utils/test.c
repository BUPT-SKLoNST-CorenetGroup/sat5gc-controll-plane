//
// Created by accel on 2021/6/5.
//
#include "test.h"

void testBuildPlmnIdentity() {
    OCTET_STRING_t * testplmnIdentity;
    const char * mcc = "208";
    const char * mnc = "93";
    testplmnIdentity = setPlmnIdentity(mcc, 3, mnc, 2);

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

void testSetAmfPointer() {
    BIT_STRING_t * test;
    test = setAmfPointer(9);
    printf("%x ", *test->buf);
    fflush(stdout);
}

void testSetSst() {
    OCTET_STRING_t * test;
    test = setSST("010203", 6);
    printf("%x %x %x", *test->buf, *(test->buf + 1), *(test->buf+2));
    fflush(stdout);
}

void testSetSd() {
    OCTET_STRING_t * test;
    test = setSd("01", 2);
    printf("%x", *test->buf);
    fflush(stdout);
}

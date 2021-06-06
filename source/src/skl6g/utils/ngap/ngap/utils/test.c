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

void testSetSd() {
    OCTET_STRING_t * test;
    test = setSd("010203", 6);
    printf("%x %x %x", *test->buf, *(test->buf + 1), *(test->buf+2));
    fflush(stdout);
}

void testSetSst() {
    OCTET_STRING_t * test;
    test = setSst("01", 2);
    printf("%x", *test->buf);
    fflush(stdout);
}

NGAP_PDU_t * test_go_buildNGSetupResponse() {
    const char* amfName = "AMF";
    ngap_PLMNIDENTITY plmnidentity1[1];
    plmnidentity1[0].MCC = "208";
    plmnidentity1[0].MCCLen = 3;
    plmnidentity1[0].MNCLen = 2;
    plmnidentity1[0].MNC = "93";
    int amfRegionID[1] = {202};
    int amfSetID[1] = {1016};
    int amfPointerID[1] = {0};
    long relativeAMFCapacity = 255;

    ngap_PLMNIDENTITY plmnidentity2[1];
    plmnidentity2[0].MCC = "208";
    plmnidentity2[0].MCCLen = 3;
    plmnidentity2[0].MNCLen = 2;
    plmnidentity2[0].MNC = "93";

    int plmnSupport_sliceSupportLen[1] = {2};
    ngap_NSSAI nssai1  = {.SST = "01", .SSTLen = 2, .SD = "010203", .SDLen = 6};
    ngap_NSSAI nssai2  = {.SST = "01", .SSTLen = 2, .SD = "112233", .SDLen = 6};
    ngap_NSSAI nssai[2] = {nssai1, nssai2};

    NGAP_PDU_t * test;
    test = go_buildNGSetupResponse(amfName,
                                   plmnidentity1, amfRegionID, amfSetID,amfPointerID,1,
                                   relativeAMFCapacity,
                                   plmnidentity2, 1, plmnSupport_sliceSupportLen, nssai);
    return test;
}

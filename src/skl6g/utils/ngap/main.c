#include <stdio.h>
#include <SliceSupportItem.h>
#include "encode.h"
#include "ngapIE.h"
#include "ngapMsg.h"
#include "./utils/utils.h"
#include <S-NSSAI.h>
#include <aper_encoder.h>
#include <malloc.h>
#include "./utils/test.h"

int main() {
//测试encode
//    testBuildPlmnIdentity();
//    testSetAmfRegionID();
//    testSetAmfSetID();
//    testSetAmfPointer();
//    testSetSst();
//    testSetSd();
//    testSetNREncryptionAlgorithms();
//    testSetNRIntegrityProtectionAlgorithms();
//    testSetEUTRAEncryptionAlgorithms();
//    testSetEUTRAIntegrityProtectionAlgorithms();
//    testSetSecurityKey();
//    testSetMaskedIMEISV();
//    NGAP_PDU_t *test;
//    test = test_go_buildNGSetupResponse();
//    test = test_go_buildDowmlinkTransport();
//test = test_go_buildInitialContextSetupRequest();
//    ssize_t encoded;
//    uint8_t *buffer;
//    buffer = Encode(asn_DEF_NGAP_PDU, test);
//    unsigned long len = malloc_usable_size(buffer) / sizeof(uint8_t);
//    for (int i = 0; i < len; i++) {
//        printf(" %x ", buffer[i]);
//    }
//    fflush(stdout);
//    return 0;

//测试get decode
//    00150044000004001b00090002f8395000000001005240170a00554552414e53494d2d676e622d3230382d39332d310066001000000000010002f839000010080102030015400140
    uint8_t buffer[72] = {0x00, 0x15, 0x00, 0x44, 0x00, 0x00, 0x04, 0x00, 0x1b, 0x00, 0x09, 0x00, 0x02, 0xf8, 0x39, 0x50,
                          0x00, 0x00, 0x00, 0x01, 0x00, 0x52, 0x40, 0x17, 0x0a, 0x00, 0x55, 0x45, 0x52, 0x41, 0x4e, 0x53,
                          0x49, 0x4d, 0x2d, 0x67, 0x6e, 0x62, 0x2d, 0x32, 0x30, 0x38, 0x2d, 0x39, 0x33, 0x2d, 0x31, 0x00,
                          0x66, 0x00, 0x10, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x02, 0xf8, 0x39, 0x00, 0x00, 0x10, 0x08,
                          0x01, 0x02, 0x03, 0x00, 0x15, 0x40, 0x01, 0x40};

    // unsigned char * res = getGlobalGNBID_gnbId(buffer, 72);
    // for(int i = 0; i < 4; i++) {
    //     printf("%hhu ", res[i]);
    //     fflush(stdout);
    // }
    //测试 getGlobalGNBID_PLMNIdentity
    // ngap_PLMNIDENTITY* x = getGlobalGNBID_PLMNIdentity(buffer,72);
    // printf("MCC is %s\n",x->MCC);
    // printf("MNC is %s\n",x->MNC);
    // printf("MCCLEN is %d\n",x->MCCLen);
    // printf("MNCLEN is %d\n",x->MNCLen);
    return 0;
}

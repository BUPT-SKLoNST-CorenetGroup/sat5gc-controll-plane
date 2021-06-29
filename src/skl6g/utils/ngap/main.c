#include <stdio.h>
#include <SliceSupportItem.h>
#include "encode.h"
#include "ngapMsg.h"
#include "./utils/utils.h"
#include <S-NSSAI.h>
#include <aper_encoder.h>
#include <malloc.h>
#include "./utils/test.h"

//int main() {
//
////    testBuildPlmnIdentity();
////    testSetAmfRegionID();
////    testSetAmfSetID();
////    testSetAmfPointer();
////    testSetSst();
////    testSetSd();
////    testSetNREncryptionAlgorithms();
////    testSetNRIntegrityProtectionAlgorithms();
////    testSetEUTRAEncryptionAlgorithms();
////    testSetEUTRAIntegrityProtectionAlgorithms();
////    testSetSecurityKey();
////    testSetMaskedIMEISV();
//    NGAP_PDU_t *test;
////    test = test_go_buildNGSetupResponse();
////    test = test_go_buildDowmlinkTransport();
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
//}

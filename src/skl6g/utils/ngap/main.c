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
#include "asn/SupportedTAItem.h"
#include "asn/TAC.h"
#include "asn/PLMNIdentity.h"
#include "asn/BroadcastPLMNList.h"
#include "asn/BroadcastPLMNItem.h"

uint8_t* transfer(uint8_t* str, int len){
    uint8_t* result = (uint8_t*)malloc(len/2*sizeof(uint8_t));
    for(int i=0;i<len;i+=2){
        uint8_t x = str[i]<<4;
        x += str[i+1];
        result[i/2] = x;
    }
    return result;
}

int main() {
////测试encode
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
////    NGAP_PDU_t *test;
////    test = test_go_buildNGSetupResponse();
////    test = test_go_buildDowmlinkTransport();
////test = test_go_buildInitialContextSetupRequest();
////    ssize_t encoded;
////    uint8_t *buffer;
////    buffer = Encode(asn_DEF_NGAP_PDU, test);
////    unsigned long len = malloc_usable_size(buffer) / sizeof(uint8_t);
////    for (int i = 0; i < len; i++) {
////        printf(" %x ", buffer[i]);
////    }
////    fflush(stdout);
////    return 0;
//
////测试get decode
////    00150044000004001b00090002f8395000000001005240170a00554552414e53494d2d676e622d3230382d39332d310066001000000000010002f839000010080102030015400140
//    uint8_t buffer[72] = {0x00, 0x15, 0x00, 0x44, 0x00, 0x00, 0x04, 0x00, 0x1b, 0x00, 0x09, 0x00, 0x02, 0xf8, 0x39, 0x50,
//                          0x00, 0x00, 0x00, 0x01, 0x00, 0x52, 0x40, 0x17, 0x0a, 0x00, 0x55, 0x45, 0x52, 0x41, 0x4e, 0x53,
//                          0x49, 0x4d, 0x2d, 0x67, 0x6e, 0x62, 0x2d, 0x32, 0x30, 0x38, 0x2d, 0x39, 0x33, 0x2d, 0x31, 0x00,
//                          0x66, 0x00, 0x10, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x02, 0xf8, 0x39, 0x00, 0x00, 0x10, 0x08,
//                          0x01, 0x02, 0x03, 0x00, 0x15, 0x40, 0x01, 0x40};
//
//    unsigned char * res = getNGSetupRequest_GlobalGNBID_gnbId(buffer, 72);
//    for(int i = 0; i < 4; i++) {
//        printf("%hhu ", res[i]);
//        fflush(stdout);
//    }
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
    NGAP_PDU_t *pdu = decode(&asn_DEF_NGAP_PDU,buffer,72);
    ngap_PLMNIDENTITY* x = getNGSetupRequest_GlobalGNBID_PLMNIdentity(pdu);
    SupportedTAList_t* y = getNGSetupRequest_SupportedTAList(pdu);
    // printf("MCC is %s\n",x->MCC);
    // printf("MNC is %s\n",x->MNC);
    // printf("MCCLEN is %d\n",x->MCCLen);
    // printf("MNCLEN is %d\n",x->MNCLen);
    printf("test\n");
    for(int i=0;i<3;i++){
        printf("%x ",y->list.array[0]->broadcastPLMNList.list.array[0]->pLMNIdentity.buf[i]);
    }
    printf("\n");
    //printf("y list size = %d\n",(*(y->list.array[0]))->tAC.buf);
    ASN_STRUCT_FREE(asn_DEF_NGAP_PDU, pdu);
    return 0;
}

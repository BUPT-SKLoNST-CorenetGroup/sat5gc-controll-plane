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

//int main() {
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
//    NGAP_PDU_t *test;
////    test = test_go_buildNGSetupResponse();
////    test = test_go_buildDowmlinkTransport();
////test = test_go_buildInitialContextSetupRequest();
////    test_buildPDUSessionResourceSetupRequestTransfer();
//    test = test_go_buildPDUSessionResourceSetupRequest();
//    ssize_t encoded;
//    uint8_t *buffer;
//    buffer = EncodeWithLen(asn_DEF_NGAP_PDU, test, &encoded);
////    unsigned long len = malloc_usable_size(buffer) / sizeof(uint8_t);
//    for (int i = 0; i < encoded; i++) {
//        printf(" %x ", buffer[i]);
//    }
//    fflush(stdout);

//测试get decode
//    00150044000004001b00090002f8395000000001005240170a00554552414e53494d2d676e622d3230382d39332d310066001000000000010002f839000010080102030015400140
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
//    uint8_t buffer[72] = {0x00, 0x15, 0x00, 0x44, 0x00, 0x00, 0x04, 0x00, 0x1b, 0x00, 0x09, 0x00, 0x02, 0xf8, 0x39, 0x50,
//                          0x00, 0x00, 0x00, 0x01, 0x00, 0x52, 0x40, 0x17, 0x0a, 0x00, 0x55, 0x45, 0x52, 0x41, 0x4e, 0x53,
//                          0x49, 0x4d, 0x2d, 0x67, 0x6e, 0x62, 0x2d, 0x32, 0x30, 0x38, 0x2d, 0x39, 0x33, 0x2d, 0x31, 0x00,
//                          0x66, 0x00, 0x10, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x02, 0xf8, 0x39, 0x00, 0x00, 0x10, 0x08,
//                          0x01, 0x02, 0x03, 0x00, 0x15, 0x40, 0x01, 0x40};
//
//    // unsigned char * res = getGlobalGNBID_gnbId(buffer, 72);
//    // for(int i = 0; i < 4; i++) {
//    //     printf("%hhu ", res[i]);
//    //     fflush(stdout);
//    // }
//    //测试 getGlobalGNBID_PLMNIdentity
//    NGAP_PDU_t *pdu = decode(&asn_DEF_NGAP_PDU,buffer,72);
//    ngap_PLMNIDENTITY* x = getNGSetupRequest_GlobalGNBID_PLMNIdentity(pdu);
//    SupportedTAList_t* y = getNGSetupRequest_SupportedTAList(pdu);
//    // printf("MCC is %s\n",x->MCC);
//    // printf("MNC is %s\n",x->MNC);
//    // printf("MCCLEN is %d\n",x->MCCLen);
//    // printf("MNCLEN is %d\n",x->MNCLen);
//    printf("test\n");
//    for(int i=0;i<3;i++){
//        printf("%x ",y->list.array[0]->broadcastPLMNList.list.array[0]->pLMNIdentity.buf[i]);
//    }
//    printf("\n");
//    //printf("y list size = %d\n",(*(y->list.array[0]))->tAC.buf);
//    ASN_STRUCT_FREE(asn_DEF_NGAP_PDU, pdu);


//    return 0;
//}

void testGetUplink() {
   uint8_t buffer[68] = {0x00, 0x2e,0x40,0x40,0x00,0x00,0x04,0x00,0x0a,0x00,0x02,0x00,0x01,0x00,0x55,0x00,0x02,0x00,0x01,0x00,
                           0x26,0x00,0x16,0x15,0x7e,0x00,0x57,0x2d,0x10,0x24,0xd6,0x3c,0xa4,0xb3,0x68,0x30,0x0f,0x8f,0x73,0x16,0x01,0x04,0x2c,0xb4,0x39,0x00,0x79,0x40,0x13,0x50,0x02,0xf8,0x39,0x00,
                           0x00,0x00,0x01,0x00,0x02,0xf8,0x39,0x00,0x00,0x01,0xe4,0x4f,0x44,0xd9};

    NGAP_PDU_t * test = decode(&asn_DEF_NGAP_PDU, buffer, 68);

    TimeStamp_t *res = getUplinkNASTransport_tAI_timeStamp(test);
  /* long * result = (long*)calloc(1, sizeof(long));
    if(integer2LONG_t(res,result) == -1) {
        printf("error");
    }
 */

    for (int i = 0; i < res->size; i++) {
        printf(" %x ", res->buf[i]);
    }
    fflush(stdout);
 }
//00 1d 00 80 92 00 00 03 00 0a 00 02 00 01 00 55 00 02 00 01 00 4a 00  7f 00 40 01 54 7e 02331fd6b9027e00680100452e0101c211000901000631310101ff09060103e80103e859322905013c3c00012204010102037900060920410101097b000880000d0408080808250908696e7465726e65741201402001020321000003008b000a01f07f0000080000000100860001000088000700000000093800

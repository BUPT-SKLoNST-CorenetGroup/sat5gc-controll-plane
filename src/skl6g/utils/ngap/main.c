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
    uint8_t* result = (uint8_t*)malloc((len/2+1)*sizeof(uint8_t));
    for(int i=0;i<len;i+=2){
        uint8_t x = str[i]<('9'+1)?str[i]-'0':str[i]-'a'+10;
        uint8_t y = str[i+1]<('9'+1)?str[i+1]-'0':str[i+1]-'a'+10;
        uint8_t z = x << 4 | (y & 0x0f);
        result[i/2] = z;
    }
    result[len/2] = '\0';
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


    //NGSetupRequest
    //char *str = "00150044000004001b00090002f8395000000001005240170a00554552414e53494d2d676e622d3230382d39332d310066001000000000010002f839000010080102030015400140";
    char *str = "000f405500000500550002000100260027267e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100007940135002f839000000010002f839000001e44f44d9005a4001200070400100";
    uint8_t* buffer = transfer(str,strlen(str));
    // unsigned char * res = getGlobalGNBID_gnbId(buffer, 72);
    // for(int i = 0; i < 4; i++) {
    //     printf("%hhu ", res[i]);
    //     fflush(stdout);
    // }
    /*--------------------------------------------解码-----------------------------------------*/
    NGAP_PDU_t *pdu = decode(&asn_DEF_NGAP_PDU,buffer,72);
    /*-----------------------------------------------------------------------------------------*/

    /*----------------------测试 getNGSetupRequest_GlobalGNBID_PLMNIdentity--------------------*/
    //ngap_PLMNIDENTITY* x = getNGSetupRequest_GlobalGNBID_PLMNIdentity(pdu);
    // printf("MCC is %s\n",x->MCC);
    // printf("MNC is %s\n",x->MNC);
    // printf("MCCLEN is %d\n",x->MCCLen);
    // printf("MNCLEN is %d\n",x->MNCLen);
    /*-----------------------------------------------------------------------------------------*/

    /*--------------------------测试 getNGSetupRequest_SupportedTAList--------------------------*/
    // SupportedTAList_t* y = getNGSetupRequest_SupportedTAList(pdu);
    // printf("test\n");
    // for(int i=0;i<3;i++){
    //     printf("%x ",y->list.array[0]->broadcastPLMNList.list.array[0]->pLMNIdentity.buf[i]);
    // }
    // printf("\n");
    /*-----------------------------------------------------------------------------------------*/

    /*--------------------------测试 getNGSetupRequest_SupportedTAList--------------------------*/
    
    /*-----------------------------------------------------------------------------------------*/
    //printf("y list size = %d\n",(*(y->list.array[0]))->tAC.buf);
    ASN_STRUCT_FREE(asn_DEF_NGAP_PDU, pdu);
    return 0;
}

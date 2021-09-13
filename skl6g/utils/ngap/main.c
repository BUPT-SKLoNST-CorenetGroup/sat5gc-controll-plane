//#include <stdio.h>
//#include <stdlib.h>
//#include <SliceSupportItem.h>
//#include "encode.h"
//#include "ngapIE.h"
//#include "ngapMsg.h"
//#include "utils/utils.h"
//#include <S-NSSAI.h>
//#include <aper_encoder.h>
//#include <malloc.h>
//#include "utils/test.h"
//#include "asn/SupportedTAItem.h"
//#include "asn/TAC.h"
//#include "asn/PLMNIdentity.h"
//#include "asn/BroadcastPLMNList.h"
//#include "asn/BroadcastPLMNItem.h"
//
//uint8_t* transfer(uint8_t* str, int len){
//    uint8_t* result = (uint8_t*)malloc(len / 2 *sizeof(uint8_t));
//    for(int i=0;i<len;i+=2){
//        uint8_t x = str[i]<('9'+1)?str[i]-'0':str[i]-'a'+10;
//        uint8_t y = str[i+1]<('9'+1)?str[i+1]-'0':str[i+1]-'a'+10;
//        uint8_t z = x << 4 | (y & 0x0f);
//        result[i/2] = z;
//    }
//    return result;
//}
//
//int main() {
//    test_go_buildPDUSessionResourceSetupRequest();
////    test()
////    return 0;
////}
//
////int test() {
//////NGSetupRequest
////    //char *str = "00150044000004001b00090002f8395000000001005240170a00554552414e53494d2d676e622d3230382d39332d310066001000000000010002f839000010080102030015400140";
////
////    char *str = "000f405500000500550002000100260027267e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100007940135002f839000000010002f839000001e44f44d9005a4001200070400100";
////    uint8_t* buffer = transfer(str,strlen(str));
////    // printf("len is %d\n",strlen(buffer)/2);
////    // printf("buffer is ");
////    // for(int i=0;i<strlen(str)/2;i++){
////    //     printf("%02x ",buffer[i]);
////    // }
////    // printf("\n");
////    /*--------------------------------------------解码-----------------------------------------*/
////    NGAP_PDU_t *pdu = decode(&asn_DEF_NGAP_PDU,buffer,strlen(str)/2);
////    if (pdu == NULL){
////        printf("pdu is null\n");
////        return 1;
////    }
////    /*-----------------------------------------------------------------------------------------*/
////
////    /*----------------------测试 getNGSetupRequest_GlobalGNBID_PLMNIdentity--------------------*/
////    //ngap_PLMNIDENTITY* x = getNGSetupRequest_GlobalGNBID_PLMNIdentity(pdu);
////    // printf("MCC is %s\n",x->MCC);
////    // printf("MNC is %s\n",x->MNC);
////    // printf("MCCLEN is %d\n",x->MCCLen);
////    // printf("MNCLEN is %d\n",x->MNCLen);
////    /*-----------------------------------------------------------------------------------------*/
////
////    /*--------------------------测试 getNGSetupRequest_SupportedTAList--------------------------*/
////    // SupportedTAList_t* y = getNGSetupRequest_SupportedTAList(pdu);
////    // printf("test\n");
////    // for(int i=0;i<3;i++){
////    //     printf("%x ",y->list.array[0]->broadcastPLMNList.list.array[0]->pLMNIdentity.buf[i]);
////    // }
////    // printf("\n");
////    /*-----------------------------------------------------------------------------------------*/
////
////    /*--------------------------测试 getNGSetupRequest_SupportedTAList--------------------------*/
////
////    /*-----------------------------------------------------------------------------------------*/
////
////    RAN_UE_NGAP_ID_t * RAN_UE_NGAP_ID = getInitialUEMessage_RAN_UE_NGAP_ID(pdu);
////    printf("RAN_UE_NGAP_ID = %d\n",*RAN_UE_NGAP_ID);
////
////    NAS_PDU_t * NAS_PDU = getInitialUEMessage_NAS_PDU(pdu);
////    printf("NAS_PDU = ");
////    for(int i=0;i<NAS_PDU->size;i++){
////        printf("%02x ",NAS_PDU->buf[i]);
////    }
////    printf("\n");
////
////    UserLocationInformationNR_t * UserLocationInformationNR = getInitialUEMessage_UserLocationInformationNR(pdu);
////    printf("UserLocationInformationNR->tAI.pLMNIdentity = ");
////    for(int i=0;i<UserLocationInformationNR->tAI.pLMNIdentity.size;i++){
////        printf("%02x ",UserLocationInformationNR->tAI.pLMNIdentity.buf[i]);
////    }
////    printf("\n");
////
////    RRCEstablishmentCause_t * RRCEstablishmentCause = getInitialUEMessage_RRCEstablishmentCause(pdu);
////    printf("RRCEstablishmentCause = %lld\n",*RRCEstablishmentCause);
////
////    UEContextRequest_t * UEContextRequest = getInitialUEMessage_UEContextRequest(pdu);
////    printf("UEContextRequest = %lld\n",*UEContextRequest);
////
////    ASN_STRUCT_FREE(asn_DEF_NGAP_PDU, pdu);
////
//}

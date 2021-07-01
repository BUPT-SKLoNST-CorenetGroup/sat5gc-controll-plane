#include "ngapIE.h"

void * getNGSetupRequestProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id) {
    for(int i = 0; i < msg->value.choice.NGSetupRequest.protocolIEs.list.count; i++) {
        NGSetupRequestIEs_t *item = msg->value.choice.NGSetupRequest.protocolIEs.list.array[i];
        if(item->id == id) {
            return (void*)&item->value.choice;
        }
    }
    return NULL;
}

long getInitiatingMessageProcedureCode(const uint8_t *buffer, size_t len, NGAP_PDU_t *pdu) {
    if(pdu == NULL) {
        printf("ERROR: getInitiatingMessageProcedureCode, pdu decode error");
        return -1;
    }
    long procedureCode = (long)pdu->choice.initiatingMessage->procedureCode;
    
    return procedureCode;
}

ngap_PLMNIDENTITY *getNGSetupRequest_GlobalGNBID_PLMNIdentity(const uint8_t *buffer, size_t len, NGAP_PDU_t *pdu) {
    ngap_PLMNIDENTITY* result = (ngap_PLMNIDENTITY*)calloc(1, sizeof(ngap_PLMNIDENTITY));

    if(pdu == NULL) {
        printf("ERROR: getGlobalGNBID_PLMNIdentity, pdu decode error");
        return result;
    }

    GlobalRANNodeID_t *globalRANNodeID = (GlobalRANNodeID_t *)getNGSetupRequestProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_GlobalRANNodeID);
    if(globalRANNodeID == NULL) {
        printf("ERROR: getGlobalGNBID_PLMNIdentity");
        return result;
    }
    GlobalGNB_ID_t* globalGNB_ID =  globalRANNodeID->choice.globalGNB_ID;
    
    //这里写个函数将globalGNB_ID->pLMNIdentity的值转换在ngap_PLMNIDENTITY result中，参考utils.c中的setPLMNIdentity;
    //这个函数定义在utils里面，还没实现，需要自己实现
    
    return result;
}

unsigned char *getNGSetupRequest_GlobalGNBID_gnbId(const uint8_t *buffer, size_t len, NGAP_PDU_t *pdu) {
    unsigned char * result;  //gnb id 应该是22-32个bit，咱们就暂时定为32吧
    if(pdu == NULL) {
        printf("ERROR: getGlobalGNBID_gnbId, pdu decode error");
        return NULL;
    }
    GlobalRANNodeID_t *globalRANNodeID = (GlobalRANNodeID_t *)getNGSetupRequestProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_GlobalRANNodeID);
    if(globalRANNodeID == NULL) {
        printf("ERROR: getGlobalGNBID_gnbId");
        return result;
    }
    GlobalGNB_ID_t * globalGNB_ID = globalRANNodeID->choice.globalGNB_ID;
    
    if(globalGNB_ID->gNB_ID.choice.gNB_ID.size < 3) {
        printf("ERROR: getGlobalGNBID_gnbId, gnb-id size error");
        return result;
    }

    result = (unsigned char *)calloc(globalGNB_ID->gNB_ID.choice.gNB_ID.size, sizeof(unsigned char));

    //有一个bit unused就暂时不处理吧。
    for(int i = 0; i < globalGNB_ID->gNB_ID.choice.gNB_ID.size; i++) {
        result[i] = globalGNB_ID->gNB_ID.choice.gNB_ID.buf[i];
    }
    return result;
}

PLMNIdentity_t * getNGSetupRequest_GlobalGNBID_gnbIdtest(const uint8_t* buffer, size_t len, NGAP_PDU_t * pdu) {
    if(pdu == NULL) {
        printf("ERROR: getGlobalGNBID_gnbId, pdu decode error");
        return NULL;
    }
    GlobalRANNodeID_t *globalRANNodeID = (GlobalRANNodeID_t *)getNGSetupRequestProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_GlobalRANNodeID);
    if(globalRANNodeID == NULL) {
        printf("ERROR: getGlobalGNBID_gnbId");
        return NULL;
    }
    return &globalRANNodeID->choice.globalGNB_ID->pLMNIdentity;
}

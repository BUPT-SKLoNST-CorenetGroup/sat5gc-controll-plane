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

void * getInitialUEMessageProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id){
    for(int i = 0; i < msg->value.choice.InitialUEMessage.protocolIEs.list.array[i]; i++) {
        InitialUEMessage_IEs_t *item = msg->value.choice.InitialUEMessage.protocolIEs.list.array[i];
        if(item->id == id) {
            return (void*)&item->value.choice;
        }
    }
    return NULL;
}

long getInitiatingMessageProcedureCode(NGAP_PDU_t *pdu) {
    if(pdu == NULL) {
        printf("ERROR: getInitiatingMessageProcedureCode, pdu decode error");
        return -1;
    }
    long procedureCode = (long)pdu->choice.initiatingMessage->procedureCode;

    return procedureCode;
}

//TO-DO
long getSuccessfulOutcomeProcedureCode(NGAP_PDU_t *pdu) {
    return 1;
}

//zbw add
ngap_PLMNIDENTITY *getNGSetupRequest_GlobalGNBID_PLMNIdentity(NGAP_PDU_t *pdu) {
    ngap_PLMNIDENTITY* result = (ngap_PLMNIDENTITY*)calloc(1, sizeof(ngap_PLMNIDENTITY));
    result->MCC = 0;
    result->MNC = 0;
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
    result = (unsigned char *)calloc(globalGNB_ID->gNB_ID.choice.gNB_ID.size, sizeof(unsigned char));
    result = getPlmnIdentity(&globalGNB_ID->pLMNIdentity);
    return result;
}

unsigned char *getNGSetupRequest_GlobalGNBID_gnbId(NGAP_PDU_t *pdu) {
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

    //有一个bit unused就暂时不处理吧。
    for(int i = 0; i < globalGNB_ID->gNB_ID.choice.gNB_ID.size; i++) {
        result[i] = globalGNB_ID->gNB_ID.choice.gNB_ID.buf[i];
    }
    return result;
}

PLMNIdentity_t *getNGSetupRequest_GlobalGNBID_gnbIdtest(NGAP_PDU_t *pdu) {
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

//zbw add
SupportedTAList_t *getNGSetupRequest_SupportedTAList(NGAP_PDU_t *pdu){
    SupportedTAList_t *supportedTAList = (SupportedTAList_t *)getNGSetupRequestProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_SupportedTAList);
    if(supportedTAList == NULL) {
        printf("ERROR: supportedTAList");
        return NULL;
    }
    return supportedTAList;
}

//zbw add
RAN_UE_NGAP_ID_t *getInitialUEMessage_RAN_UE_NGAP_ID(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getInitialUEMessage_RAN_UE_NGAP_ID, pdu decode error\n");
        return NULL;
    }
    RAN_UE_NGAP_ID_t *RAN_UE_NGAP_ID = (RAN_UE_NGAP_ID_t *)getInitialUEMessageProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_RAN_UE_NGAP_ID);
    if (RAN_UE_NGAP_ID == NULL){
        printf("ERROR: RAN_UE_NGAP_ID\n");
        return NULL;
    }
    return RAN_UE_NGAP_ID;
}

//zbw add
NAS_PDU_t *getInitialUEMessage_NAS_PDU(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getInitialUEMessage_NAS_PDU, pdu decode error\n");
        return NULL;
    }
    NAS_PDU_t *NAS_PDU = (NAS_PDU_t *)getInitialUEMessageProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_NAS_PDU);
    if (NAS_PDU == NULL){
        printf("ERROR: NAS_PDU\n");
        return NULL;
    }
    return NAS_PDU;
}

//zbw add

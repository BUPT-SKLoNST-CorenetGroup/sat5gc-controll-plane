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
    for(int i = 0; i < msg->value.choice.InitialUEMessage.protocolIEs.list.count; i++) {
        InitialUEMessage_IEs_t *item = msg->value.choice.InitialUEMessage.protocolIEs.list.array[i];
        if(item->id == id) {
            return (void*)&item->value.choice;
        }
    }
    return NULL;
}

void * getUplinkNASTransportProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id){
    for(int i=0; i < msg->value.choice.UplinkNASTransport.protocolIEs.list.count;i++){
        UplinkNASTransport_IEs_t *item = msg->value.choice.UplinkNASTransport.protocolIEs.list.array[i];
        if(item->id == id){
            return (void*)&item->value.choice;
        }
    }
    return NULL;
}

void * getInitialContextResponseProtocolIE(SuccessfulOutcome_t *msg, ProtocolIE_ID_t id){
    for(int i=0; i< msg->value.choice.InitialContextSetupResponse.protocolIEs.list.count; i++){
        InitialContextSetupResponseIEs_t *item = msg->value.choice.InitialContextSetupResponse.protocolIEs.list.array[i];
        if(item->id == id){
            return (void*)&item->value.choice;
        }
    }
    return NULL;
}

void * getPDUSessionResourceSetupResponseProtocolIE(SuccessfulOutcome_t *msg,ProtocolIE_ID_t id){
    for(int i=0;i<msg->value.choice.PDUSessionResourceSetupResponse.protocolIEs.list.count; i++){
        PDUSessionResourceSetupResponseIEs_t *item = msg->value.choice.PDUSessionResourceSetupResponse.protocolIEs.list.array[i];
        if(item->id == id){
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

int getPduPresent(NGAP_PDU_t *pdu) {
    return (int)pdu->present;
}

//zbw add
//NGSetupRequest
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
    //result = (unsigned char *)calloc(globalGNB_ID->gNB_ID.choice.gNB_ID.size, sizeof(unsigned char));
    result = getPlmnIdentity(&globalGNB_ID->pLMNIdentity);
    return result;
}

BIT_STRING_t *getNGSetupRequest_GlobalGNBID_gnbId(NGAP_PDU_t *pdu) {
    BIT_STRING_t * result;  //gnb id 应该是22-32个bit，咱们就暂时定为32吧
    if(pdu == NULL) {
        printf("ERROR: getGlobalGNBID_gnbId, pdu decode error");
        return NULL;
    }
    GlobalRANNodeID_t *globalRANNodeID = (GlobalRANNodeID_t *)getNGSetupRequestProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_GlobalRANNodeID);
    if(globalRANNodeID == NULL) {
        printf("ERROR: getGlobalGNBID_gnbId");
        return NULL;
    }
    GlobalGNB_ID_t * globalGNB_ID = globalRANNodeID->choice.globalGNB_ID;
    
    if(globalGNB_ID->gNB_ID.choice.gNB_ID.size < 3) {
        printf("ERROR: getGlobalGNBID_gnbId, gnb-id size error");
        return NULL;
    }
    result = &globalGNB_ID->gNB_ID.choice.gNB_ID;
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


//InitialUEMessage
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
UserLocationInformationNR_t *getInitialUEMessage_UserLocationInformationNR(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getInitialUEMessage_UserLocationInformationNR, pdu decode error\n");
        return NULL;
    }
    UserLocationInformation_t *UserLocationInformation = (UserLocationInformation_t*)getInitialUEMessageProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_UserLocationInformation);
    if (UserLocationInformation == NULL){
        printf("ERROR: UserLocationInformation\n");
        return NULL;
    }
    UserLocationInformationNR_t *UserLocationInformationNR = UserLocationInformation->choice.userLocationInformationNR;
    return UserLocationInformationNR;
}

//zbw add
RRCEstablishmentCause_t *getInitialUEMessage_RRCEstablishmentCause(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getInitialUEMessage_RRCEstablishmentCause, pdu decode error\n");
        return NULL;
    }
    RRCEstablishmentCause_t *RRCEstablishmentCause = (RRCEstablishmentCause_t*)getInitialUEMessageProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_RRCEstablishmentCause);
    if (RRCEstablishmentCause == NULL){
        printf("ERROR: RRCEstablishmentCause\n");
        return NULL;
    }
    return RRCEstablishmentCause;
}

//zbw add
UEContextRequest_t *getInitialUEMessage_UEContextRequest(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getInitialUEMessage_UEContextRequest, pdu decode error\n");
        return NULL;
    }
    UEContextRequest_t *UEContextRequest = (UEContextRequest_t*)getInitialUEMessageProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_UEContextRequest);
    if (UEContextRequest == NULL){
        printf("ERROR: UEContextRequest\n");
        return NULL;
    }
    return UEContextRequest;
}


//NGSetupRequest
RANNodeName_t *getNGSetupRequest_RANNodeName_ranNodeName(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getNGSetupRequest_RANNodeName_ranNodeName, pdu decode error");
        return NULL;
    }
    RANNodeName_t * result = (RANNodeName_t *)getNGSetupRequestProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_RANNodeName);
    if(result == NULL){
        printf("ERROR: getNGSetupRequest_RANNodeName_ranNodeName");
        return result;
    }
    return result;
}

PagingDRX_t *getNGSetupRequest_PagingDRX_pagingDRX(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getNGSetupRequest_PagingDRX_pagingDRX, pdu decode error");
        return NULL;
    }
    PagingDRX_t * result = (PagingDRX_t *)getNGSetupRequestProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_DefaultPagingDRX);
    if(result == NULL){
        printf("ERROR: getNGSetupRequest_PagingDRX_pagingDRX");
        return result;
    }
    return result;
}


// UplinkNASTransport

TimeStamp_t *getUplinkNASTransport_tAI_timeStamp(NGAP_PDU_t *pdu){
    if(pdu == NULL){
        printf("ERROR: getUplinkNASTransport_tAI_timeStamp, pdu decode error");
        return NULL;
    }
    UserLocationInformation_t *userLocationInformation = (UserLocationInformation_t *) getUplinkNASTransportProtocolIE(pdu->choice.initiatingMessage,ProtocolIE_ID_id_UserLocationInformation);
    if(userLocationInformation == NULL){
        printf("ERROR: getUplinkNASTransport_tAI_timeStamp");
        return NULL;
    }
    return userLocationInformation->choice.userLocationInformationNR->timeStamp;
}

TAC_t *getUplinkNASTransport_tAI_tAC(NGAP_PDU_t *pdu){
    if(pdu == NULL){
        printf("ERROR: getUplinkNASTransport_tAI_timeStamp, pdu decode error");
        return NULL;
    }
    UserLocationInformation_t *userLocationInformation = (UserLocationInformation_t *) getUplinkNASTransportProtocolIE(pdu->choice.initiatingMessage,ProtocolIE_ID_id_UserLocationInformation);
    if(userLocationInformation == NULL){
        printf("ERROR: getUplinkNASTransport_tAI_timeStamp");
        return NULL;
    }
    return &userLocationInformation->choice.userLocationInformationNR->tAI.tAC;
}

PLMNIdentity_t *getUplinkNASTransport_tAI_PLMNIdentity(NGAP_PDU_t *pdu){
    if(pdu == NULL){
        printf("ERROR: getUplinkNASTransport_tAI_PLMNIdentity, pdu decode error");
        return NULL;
    }
    UserLocationInformation_t *userLocationInformation = (UserLocationInformation_t *) getUplinkNASTransportProtocolIE(pdu->choice.initiatingMessage,ProtocolIE_ID_id_UserLocationInformation);
    if(userLocationInformation == NULL){
        printf("ERROR: getUplinkNASTransport_tAI_PLMNIdentity");
        return NULL;
    }
    return &userLocationInformation->choice.userLocationInformationNR->tAI.pLMNIdentity;
}

NRCellIdentity_t *getUplinkNASTransport_nr_CGI_nRCell(NGAP_PDU_t *pdu){
    if(pdu==NULL){
        printf("ERROR: getUplinkNASTransport_nr_CGI_nRCell, pdu decode error");
        return NULL;
    }
    UserLocationInformation_t *userLocationInformation = (UserLocationInformation_t *) getUplinkNASTransportProtocolIE(pdu->choice.initiatingMessage,ProtocolIE_ID_id_UserLocationInformation);
    if(userLocationInformation == NULL){
        printf("ERROR: getUplinkNASTransport_nr_CGI");
        return NULL;
    }
    return &userLocationInformation->choice.userLocationInformationNR->nR_CGI.nRCellIdentity;
}

PLMNIdentity_t *getUplinkNASTransport_nr_CGI(NGAP_PDU_t *pdu){
    if(pdu == NULL){
        printf("ERROR: getUplinkNASTransport_nr_CGI, pdu decode error");
        return NULL;
    }
    UserLocationInformation_t *userLocationInformation = (UserLocationInformation_t *) getUplinkNASTransportProtocolIE(pdu->choice.initiatingMessage,ProtocolIE_ID_id_UserLocationInformation);
    if(userLocationInformation == NULL){
        printf("ERROR: getUplinkNASTransport_nr_CGI");
        return NULL;
    }
    return &userLocationInformation->choice.userLocationInformationNR->nR_CGI.pLMNIdentity;
}

NAS_PDU_t *getUplinkNASTransport_NAS_PDU(NGAP_PDU_t *pdu){ //OCTET_STRING_t -> uint8 buff
    if(pdu == NULL){
        printf("ERROR: getUplinkNASTransport_NAS_PDU, pdu decode error");
        return NULL;
    }
    NAS_PDU_t *result = (NAS_PDU_t *) getUplinkNASTransportProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_NAS_PDU);
    if(result == NULL){
        printf("ERROR: getUplinkNASTransport_NAS_PDU");
        return result;
    }
    return result;
}

RAN_UE_NGAP_ID_t *getUplinkNASTransport_RAN_UE_NGAP_ID(NGAP_PDU_t *pdu){ //unsigned long
    if(pdu == NULL){
        printf("ERROR: getUplinkNASTransport_RAN_UE_NGAP_ID, pdu decode error");
        return NULL;
    }
    RAN_UE_NGAP_ID_t *result = (RAN_UE_NGAP_ID_t *) getUplinkNASTransportProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_RAN_UE_NGAP_ID);
    if(result == NULL){
        printf("ERROR: getUplinkNASTransport_RAN_UE_NGAP_ID");
        return result;
    }
    return result;
}

AMF_UE_NGAP_ID_t *getUplinkNASTransport_AMF_UE_NGAP_ID(NGAP_PDU_t *pdu){
    if(pdu == NULL){
        printf("ERROR: getUplinkNASTransport_AMF_UE_NGAP_ID, pdu decode error");
        return NULL;
    }
    AMF_UE_NGAP_ID_t *result = (AMF_UE_NGAP_ID_t *)getUplinkNASTransportProtocolIE(pdu->choice.initiatingMessage, ProtocolIE_ID_id_AMF_UE_NGAP_ID);
    if(result == NULL){
        printf("ERROR: getUplinkNASTransport_AMF_UE_NGAP_ID");
        return result;
    }
    return result;
}

//InitialContextResponse

RAN_UE_NGAP_ID_t *getInitialContextResponse_RAN_UE_NGAP_ID(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getInitialContextResponse_RAN_UE_NGAP_ID, pdu decode error");
        return NULL;
    }
    RAN_UE_NGAP_ID_t *result = (RAN_UE_NGAP_ID_t *) getInitialContextResponseProtocolIE(pdu->choice.successfulOutcome, ProtocolIE_ID_id_RAN_UE_NGAP_ID);
    if(result == NULL){
        printf("ERROR: getInitialContextResponse_RAN_UE_NGAP_ID");
        return result;
    }
    return result;
}

AMF_UE_NGAP_ID_t  *getInitialContextResponse_AMF_UE_NGAP_ID(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getInitialContextResponse_AMF_UE_NGAP_ID, pdu decode error");
        return NULL;
    }
    AMF_UE_NGAP_ID_t *result=(AMF_UE_NGAP_ID_t *) getInitialContextResponseProtocolIE(pdu->choice.successfulOutcome, ProtocolIE_ID_id_AMF_UE_NGAP_ID);
    if(result == NULL){
        printf("ERROR: getInitialContextResponse_AMF_UE_NGAP_ID");
        return result;
    }
    return result;
}

//PDUSessionResourceSetupResponse
//拿出List中对应pos的值

int getPDUSessionResourceSetupResponse_PDUSessionResourceSetupListSURes_count(NGAP_PDU_t *pdu) {
    if(pdu == NULL) {
        printf("ERROR: getPDUSessionResourceSetupResponse_PDUSessionResourceSetupListSURes_count, pdu decode error");
        return NULL;
    }
    PDUSessionResourceSetupListSURes_t *pduSessionResourceSetupListSuRes = (PDUSessionResourceSetupListSURes_t *) getPDUSessionResourceSetupResponseProtocolIE(pdu->choice.successfulOutcome, ProtocolIE_ID_id_PDUSessionResourceSetupListSURes);
    if(pduSessionResourceSetupListSuRes == NULL){
        printf("ERROR: getPDUSessionResourceSetupResponse_PDUSessionResourceSetupListSURes_count pduSessionResourceSetupListSuRes error" );
        return NULL;
    }
    return pduSessionResourceSetupListSuRes->list.count;
}

OCTET_STRING_t *getPDUSessionResourceSetupResponse_pDUSessionResourceSetupResponseTransfer(NGAP_PDU_t *pdu, int pos){
    if(pdu == NULL) {
        printf("ERROR: getPDUSessionResourceSetupResponse_pDUSessionResourceSetupResponseTransfer, pdu decode error");
        return NULL;
    }
    PDUSessionResourceSetupListSURes_t *pduSessionResourceSetupListSuRes = (PDUSessionResourceSetupListSURes_t *) getPDUSessionResourceSetupResponseProtocolIE(pdu->choice.successfulOutcome, ProtocolIE_ID_id_PDUSessionResourceSetupListSURes);
    if(pduSessionResourceSetupListSuRes == NULL){
        printf("ERROR: getPDUSessionResourceSetupResponse_pDUSessionResourceSetupResponseTransfer pduSessionResourceSetupListSuRes error" );
        return NULL;
    }
    PDUSessionResourceSetupItemSURes_t *pduSessionResourceSetupItemSuRes = pduSessionResourceSetupListSuRes->list.array[pos];
    if(pduSessionResourceSetupItemSuRes == NULL){
        printf("ERROR: getPDUSessionResourceSetupResponse_PpDUSessionResourceSetupResponseTransfer pduSessionResourceSetupItemSuRes error" );
        return NULL;
    }
    return &pduSessionResourceSetupItemSuRes->pDUSessionResourceSetupResponseTransfer;
}


//拿出List中对应pos的值
PDUSessionID_t *getPDUSessionResourceSetupResponse_PDUSessionID(NGAP_PDU_t *pdu, int pos){
    if(pdu == NULL) {
        printf("ERROR: getPDUSessionResourceSetupResponse_PDUSessionID, pdu decode error");
        return NULL;
    }
    PDUSessionResourceSetupListSURes_t *pduSessionResourceSetupListSuRes = ( PDUSessionResourceSetupListSURes_t *) getPDUSessionResourceSetupResponseProtocolIE(pdu->choice.successfulOutcome, ProtocolIE_ID_id_PDUSessionResourceSetupListSURes);
    if(pduSessionResourceSetupListSuRes == NULL){
        printf("ERROR: getPDUSessionResourceSetupResponse_PDUSessionID pduSessionResourceSetupListSuRes error" );
        return NULL;
    }
    PDUSessionResourceSetupItemSURes_t *pduSessionResourceSetupItemSuRes = pduSessionResourceSetupListSuRes->list.array[pos];
    if(pduSessionResourceSetupItemSuRes == NULL){
        printf("ERROR: getPDUSessionResourceSetupResponse_PDUSessionID pduSessionResourceSetupItemSuRes error" );
        return NULL;
    }
    return &pduSessionResourceSetupItemSuRes->pDUSessionID;
}

RAN_UE_NGAP_ID_t *getPDUSessionResourceSetupResponse_RAN_UE_NGAP_ID(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getPDUSessionResourceSetupResponse_RAN_UE_NGAP_ID, pdu decode error");
        return NULL;
    }
    RAN_UE_NGAP_ID_t *result = (RAN_UE_NGAP_ID_t *) getPDUSessionResourceSetupResponseProtocolIE(pdu->choice.successfulOutcome, ProtocolIE_ID_id_RAN_UE_NGAP_ID);
    if(result == NULL){
        printf("ERROR: getPDUSessionResourceSetupResponse_RAN_UE_NGAP_ID");
        return result;
    }
    return result;
}

AMF_UE_NGAP_ID_t *getPDUSessionResourceSetupResponse_AMF_UE_NGAP_ID(NGAP_PDU_t *pdu){
    if(pdu == NULL) {
        printf("ERROR: getPDUSessionResourceSetupResponse_AMF_UE_NGAP_ID, pdu decode error");
        return NULL;
    }
    AMF_UE_NGAP_ID_t *result=(AMF_UE_NGAP_ID_t *) getPDUSessionResourceSetupResponseProtocolIE(pdu->choice.successfulOutcome, ProtocolIE_ID_id_AMF_UE_NGAP_ID);
    if(result == NULL){
        printf("ERROR: getPDUSessionResourceSetupResponse_AMF_UE_NGAP_ID");
        return result;
    }
    return result;
}

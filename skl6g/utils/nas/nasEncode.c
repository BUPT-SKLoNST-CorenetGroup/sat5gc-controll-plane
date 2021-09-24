#include"nasEncode.h"


// message Encode
void messageRegistrationRequestEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationRequest *messageRegistrationRequeset){

    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageRegistrationRequeset->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    // printf("start: %ul\n", start);
    // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
    
    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageRegistrationRequeset->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    // printf("%lx %ul\n", encodeBuffer->buffer[1], encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)REGISTRATION_REQUEST;
    (encodeBuffer->loc)++;
    // printf("%lx %ul\n", encodeBuffer->buffer[2], encodeBuffer->loc);

    uint8_t octet3 = (messageRegistrationRequeset->ngKSI << 4) + messageRegistrationRequeset->fiveGSRegistrationType;
    *(encodeBuffer->loc) = octet3;
    (encodeBuffer->loc)++;

    if(messageRegistrationRequeset->fivegsMobileId)
        ieFiveGSMobileIdentityEncode(&(encodeBuffer->loc), messageRegistrationRequeset->fivegsMobileId);

    if(messageRegistrationRequeset->fiveGMMCapability)
        ieFiveGMMCapabilityEncode(&(encodeBuffer->loc), messageRegistrationRequeset->fiveGMMCapability);
    
    if(messageRegistrationRequeset->ueSecurityCapability)
        ieUESecurityCapabilityEncode(&(encodeBuffer->loc), messageRegistrationRequeset->ueSecurityCapability);

    if(messageRegistrationRequeset->requestedNSSAI)
        ieNSSAIEncode(&(encodeBuffer->loc), messageRegistrationRequeset->requestedNSSAI);

    if(messageRegistrationRequeset->fiveGSUpdateType)
        ieFiveGSUpdateTypeEncode(&(encodeBuffer->loc), messageRegistrationRequeset->fiveGSUpdateType);

    // printf("%ul %ul\n", start, encodeBuffer->loc);
    encodeBuffer->len = (uint32_t)((encodeBuffer->loc) - start);
}

void messageAuthenticationRequestEncode(struct EncodeBuffer *encodeBuffer, struct MessageAuthenticationRequest *messageAuthenticationRequest){
    
    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageAuthenticationRequest->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("start: %ul\n", start);
    printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
    
    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageAuthenticationRequest->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[1], encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)AUTHENTICATION_REQUEST;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[2], encodeBuffer->loc);

    char octet3 = 0x00;
    octet3 = octet3 << 4 + messageAuthenticationRequest->ngKSI;
    *(encodeBuffer->loc) = octet3;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[3], encodeBuffer->loc);

    if(messageAuthenticationRequest->abba){
        ieABBAEncode(&(encodeBuffer->loc), messageAuthenticationRequest->abba);
    }

    if(messageAuthenticationRequest->authenticationParameterRAND){
        ieAuthenticationParameterRANDEncode(&(encodeBuffer->loc), messageAuthenticationRequest->authenticationParameterRAND);
    }

    if(messageAuthenticationRequest->authenticationParameterAUTN){
        ieAuthenticationParameterAUTNEncode(&(encodeBuffer->loc), messageAuthenticationRequest->authenticationParameterAUTN);
    }

    if(messageAuthenticationRequest->eapMessage){
        ieEAPMessageEncode(&(encodeBuffer->loc), messageAuthenticationRequest->eapMessage);
    }


    encodeBuffer->len = (uint32_t)((encodeBuffer->loc) - start);
}


void messageSecurityCommandEncode(struct EncodeBuffer *encodeBuffer, struct MessageSecurityModeCommand* messageSecurityModeCommand){

    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        printf("Buffer loc initialization!\n");
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageSecurityModeCommand->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("start: %ul\n", start);
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageSecurityModeCommand->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)SECURITY_MODE_COMMAND;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    ieNasSecurityAlgorithmsEncode(&(encodeBuffer->loc), messageSecurityModeCommand->selectedNasSecurityAlgorithm);

    char octet3 = (uint8_t)0x00;
    octet3 = octet3 << 4 + messageSecurityModeCommand->ngSKI;
    *(encodeBuffer->loc) = octet3;
    (encodeBuffer->loc)++;
    fprintf(stderr, "%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    ieUESecurityCapabilityEncode(&(encodeBuffer->loc), messageSecurityModeCommand->replayedUESecurityCapability);
    // printf("ieSecurityCapability encode\n");
    fprintf(stderr, "ieSecurityCapability encode\n");

    if(messageSecurityModeCommand->imeisvRequest){
        ieIMEISVEncode(&(encodeBuffer->loc), messageSecurityModeCommand->imeisvRequest);
        fprintf(stderr, "imeiSV encode\n");
    }

    if(messageSecurityModeCommand->additional5gSecurityInformation){
        ieAdditional5gSecurityInformationEncode(&(encodeBuffer->loc), messageSecurityModeCommand->additional5gSecurityInformation);
        fprintf(stderr, "addtionalSI encode\n");
    }
}


void messageRegistrationAcceptEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationAccept *messageRegistrationAccept){
    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        printf("Buffer loc initialization!\n");
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageRegistrationAccept->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("start: %ul\n", start);
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageRegistrationAccept->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)REGISTRATION_ACCEPT;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    ieFiveGSRegistrationResultEncode(&(encodeBuffer->loc), messageRegistrationAccept->fiveGSRegistrationResult);

    if(messageRegistrationAccept->fiveG_GUTI)
        ieFiveGSMobileIdentityEncode(&(encodeBuffer->loc), messageRegistrationAccept->fiveG_GUTI);

    if(messageRegistrationAccept->TAIlist)
        ieFiveGSTrackingAreaIdentityListEncode(&(encodeBuffer->loc), messageRegistrationAccept->TAIlist);
    
    if(messageRegistrationAccept->selecedNSSAI)
        ieNSSAIEncode(&(encodeBuffer->loc), messageRegistrationAccept->selecedNSSAI);

    if(messageRegistrationAccept->T3502)
        ieGPRSTimer2Encode(&(encodeBuffer->loc), messageRegistrationAccept->T3502);

    if(messageRegistrationAccept->T3512)
        ieGPRSTimer2Encode(&(encodeBuffer->loc), messageRegistrationAccept->T3512);
    
}

// ieEncode

// 目前并不准确，仅仅是SUPI和GUTI的编码
// TODO 补充GUTI编码，可以和SUPI合并或者分开
void ieFiveGSMobileIdentityEncode(char** stream, struct FiveGSMobileIdentity *fivegsMobileId){
    
    // 如果ieId不为0，需要将其编码进来，此处暂时不存在
    **stream = fivegsMobileId->ieId;
    (*stream)++;

    char* lenloc = *stream;
    (*stream)++;

    char octet = 0x00;
    octet += fivegsMobileId->supiFormat;
    octet = (octet << 4) + fivegsMobileId->typeIdentity;
    **stream = octet;
    (*stream)++;

    // mcc && mnc
    uint32_t tmpMcc = fivegsMobileId->mcc;
    uint32_t tmpMnc = fivegsMobileId->mnc;

    char mcc3 = (uint8_t)tmpMcc%10;
    tmpMcc/=10;
    char mcc2 = (uint8_t)tmpMcc%10;
    tmpMcc/=10;
    char mcc1 = (uint8_t)tmpMcc%10;

    char mnc1 = (uint8_t)tmpMnc%10;
    tmpMnc/=10;
    char mnc2 = (uint8_t)tmpMnc%10;
    tmpMnc/=10;
    char mnc3 = (uint8_t)tmpMnc%10;
    if(mnc3 == 0)
        mnc3 = (uint8_t)0x0F;

    char octet2 = mcc2;
    octet2 = (uint8_t)(octet2 << 4) + mcc1;
    **stream = octet2;
    (*stream)++;

    char octet3 = mnc3;
    octet3 = (octet3 << 4) + mcc3;
    **stream = octet3;
    (*stream)++;

    char octet4 = mnc1;
    octet4 = (octet4 << 4) + mnc2;
    **stream = octet4;
    (*stream)++;

    // Routing Indicator
    uint32_t tmpRi = fivegsMobileId->routingIndicator;
    char ri4 = (uint8_t)tmpRi%10;
    tmpRi/=10;
    char ri3 = (uint8_t)tmpRi%10;
    tmpRi/=10;
    char ri2 = (uint8_t)tmpRi%10;
    tmpRi/=10;
    char ri1 = (uint8_t)tmpRi%10;

    char octet5 = ri2;
    octet5 = (octet5 << 4) + ri1;
    **stream = octet5;
    (*stream)++;

    char octet6 = ri4;
    octet6 = (octet6 << 4) + ri3;
    **stream = octet6;
    (*stream)++;

    // protection Scheme
    char octet7 = 0x00;
    octet7 = (octet7 << 4) + fivegsMobileId->protectionSchemeId;
    **stream = octet7;
    (*stream)++;

    **stream = fivegsMobileId->homeNetworkPKI;
    (*stream)++;

    // MSIN
    **stream = (uint8_t)((0x000000FF00000000 & fivegsMobileId->MSIN) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & fivegsMobileId->MSIN) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & fivegsMobileId->MSIN) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & fivegsMobileId->MSIN) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & fivegsMobileId->MSIN);
    (*stream)++;

    *lenloc = (uint8_t)(*stream - lenloc) - 1;
}

void ieFiveGMMCapabilityEncode(char** stream, struct FiveGMMCapability *fiveGMMCapability){
    **stream = FIVEG_MM_CAPABILITY;
    (*stream)++;

    uint8_t tmplen = *(fiveGMMCapability->length);
    **stream = tmplen;
    (*stream)++;
    
    if(tmplen){
        **stream = fiveGMMCapability->capabilitySet1;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = fiveGMMCapability->capabilitySet2;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = fiveGMMCapability->capabilitySet3;
        (*stream)++;
    }
}

void ieUESecurityCapabilityEncode(char** stream, struct UESecurityCapability *ueSecurityCapability){
    if(ueSecurityCapability->ieId != (uint8_t)0x00){
        **stream = UE_SECUTIRY_CAPABILITY;
        (*stream)++;
    }

    uint8_t tmplen = *(ueSecurityCapability->length);
    **stream = tmplen;
    (*stream)++;
    
    if(tmplen){
        **stream = ueSecurityCapability->capabilitySet1;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = ueSecurityCapability->capabilitySet2;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = ueSecurityCapability->capabilitySet3;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = ueSecurityCapability->capabilitySet4;
        (*stream)++;
    }
}

void ieNSSAIEncode(char** stream, struct NSSAI *requestedNSSAI){
    **stream = REQUESTED_NSSAI;
    (*stream)++;

    char* lenloc = *stream;
    (*stream)++;

    **stream = (uint8_t)4;
    (*stream)++;

    **stream = requestedNSSAI->SST;
    (*stream)++;

    **stream = (uint8_t)((0xFF0000 & requestedNSSAI->SD) >> 16);
    (*stream)++;

    **stream = (uint8_t)((0x00FF00 & requestedNSSAI->SD) >> 8);
    (*stream)++;

    **stream = (uint8_t)((0x0000FF & requestedNSSAI->SD));
    (*stream)++;

    *lenloc = *stream - lenloc - 1;
}

void ieFiveGSUpdateTypeEncode(char** stream, struct FiveGSUpdateType *fiveGSUpdateType){
    **stream = FIVEGS_UPDATE_TYPE;
    (*stream)++;

    uint8_t tmplen = *(fiveGSUpdateType->length);
    **stream = tmplen;
    (*stream)++;
    
    **stream = fiveGSUpdateType->typeSet;
    (*stream)++;
}


void ieABBAEncode(char** stream, struct ABBA *abba){
    if(abba->ieId != 0){
        **stream = MT_ABBA;
        (*stream)++;
    }

    if(abba->length){
        **stream = *(abba->length);
    }
    else{
        abba->length = calloc(1, sizeof(uint16_t));
        *(abba->length) = 2;
        **stream = *(abba->length);
    }
    (*stream)++;
    
    memcpy(*stream, &(abba->abba), sizeof(uint16_t));
    (*stream)+=2;
}


void ieAuthenticationParameterRANDEncode(char** stream, struct AuthenticationParameterRAND *authenticationParameterRAND){
    **stream = AUTHENTICATION_PARAMETER_RAND;
    (*stream)++;

    // rand1, 8 bytes
    **stream = (uint8_t)((0xFF00000000000000 & authenticationParameterRAND->rand1) >> 56);
    (*stream)++;

    **stream = (uint8_t)((0x00FF000000000000 & authenticationParameterRAND->rand1) >> 48);
    (*stream)++;

    **stream = (uint8_t)((0x0000FF0000000000 & authenticationParameterRAND->rand1) >> 40);
    (*stream)++;

    **stream = (uint8_t)((0x000000FF00000000 & authenticationParameterRAND->rand1) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & authenticationParameterRAND->rand1) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & authenticationParameterRAND->rand1) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & authenticationParameterRAND->rand1) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & authenticationParameterRAND->rand1);
    (*stream)++;

    // rand2, 8 bytes
    **stream = (uint8_t)((0xFF00000000000000 & authenticationParameterRAND->rand2) >> 56);
    (*stream)++;

    **stream = (uint8_t)((0x00FF000000000000 & authenticationParameterRAND->rand2) >> 48);
    (*stream)++;

    **stream = (uint8_t)((0x0000FF0000000000 & authenticationParameterRAND->rand2) >> 40);
    (*stream)++;

    **stream = (uint8_t)((0x000000FF00000000 & authenticationParameterRAND->rand2) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & authenticationParameterRAND->rand2) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & authenticationParameterRAND->rand2) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & authenticationParameterRAND->rand2) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & authenticationParameterRAND->rand2);
    (*stream)++;
}


void ieAuthenticationParameterAUTNEncode(char** stream, struct AuthenticationParameterAUTN *authenticationParameterAUTN){
    **stream = AUTHENTICATION_PARAMETER_AUTN;
    (*stream)++;

    char* tmplen = *stream;
    (*stream)++;

    // sqnXorAk, 6 bytes
    **stream = (uint8_t)((0x0000FF0000000000 & authenticationParameterAUTN->sqnXorAk) >> 40);
    (*stream)++;

    **stream = (uint8_t)((0x000000FF00000000 & authenticationParameterAUTN->sqnXorAk) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & authenticationParameterAUTN->sqnXorAk) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & authenticationParameterAUTN->sqnXorAk) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & authenticationParameterAUTN->sqnXorAk) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & authenticationParameterAUTN->sqnXorAk);
    (*stream)++;

    // AMF 2byte
    **stream = (uint8_t)(0xFF00 & authenticationParameterAUTN->amf);
    (*stream)++;

    **stream = (uint8_t)(0x00FF & authenticationParameterAUTN->amf);
    (*stream)++;

    // MAC, 8 bytes
    **stream = (uint8_t)((0xFF00000000000000 & authenticationParameterAUTN->mac) >> 56);
    (*stream)++;

    **stream = (uint8_t)((0x00FF000000000000 & authenticationParameterAUTN->mac) >> 48);
    (*stream)++;

    **stream = (uint8_t)((0x0000FF0000000000 & authenticationParameterAUTN->mac) >> 40);
    (*stream)++;

    **stream = (uint8_t)((0x000000FF00000000 & authenticationParameterAUTN->mac) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & authenticationParameterAUTN->mac) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & authenticationParameterAUTN->mac) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & authenticationParameterAUTN->mac) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & authenticationParameterAUTN->mac);
    (*stream)++;
}


// TODO
void ieEAPMessageEncode(char **stream, struct EAPMessage *eapMessage){

}


void ieNasSecurityAlgorithmsEncode(char **stream, struct NasSecurityAlgorithms *nasSecurityAlgorithms){

    if(nasSecurityAlgorithms->ieId != (uint8_t)0x00){
        **stream = nasSecurityAlgorithms->ieId;
        (*stream)++;
    }

    char octet = nasSecurityAlgorithms->caAlgorithm;
    octet = (uint8_t)((octet << 4) + nasSecurityAlgorithms->iaAlgorithm);
    **stream = octet;
    (*stream)++;
}


void ieIMEISVEncode(char **stream, struct IMEISVRequest *imeiSV){
    char octet = imeiSV->ieId == (uint8_t)0x00 ? (uint8_t)0x0E : imeiSV->ieId;
    octet = (uint8_t)(octet << 4) + imeiSV->requestContent;
    **stream = octet;
    (*stream)++;
}


void ieAdditional5gSecurityInformationEncode(char **stream, struct Additional5gSecurityInformation *additional5gSecurityInformation){

    **stream = additional5gSecurityInformation->ieId;
    (*stream)++;

    **stream = *(additional5gSecurityInformation->length);
    (*stream)++;

    **stream = additional5gSecurityInformation->RinmrAndHdp;
    (*stream)++;
}


void ieFiveGSRegistrationResultEncode(char **stream, struct FiveGSRegistrationResult *fiveGSRegistrationResult){

    if(fiveGSRegistrationResult->ieId != 0x00){
        **stream = fiveGSRegistrationResult->ieId;
        (*stream)++;
    }

    **stream = *(fiveGSRegistrationResult->length);
    (*stream)++;

    // Spare | Spare | Spare | Emergency registered | 
    // NSSAA Performed | SMS allowed | 5GS registration result value
    **stream = fiveGSRegistrationResult->resultVal;
    (*stream)++;

}

//并不准确，理论上应该是
void ieFiveGSTrackingAreaIdentityListEncode(char **stream, struct FiveGSTrackingAreaIdentityList *fiveGSTrackingAreaIdentityList){

    if(fiveGSTrackingAreaIdentityList->ieId != 0x00){
        **stream = fiveGSTrackingAreaIdentityList->ieId;
        (*stream)++;
    }

    fiveGSTrackingAreaIdentityList->length = *stream;

    char octet = fiveGSTrackingAreaIdentityList->listElementType;
    octet = octet << 5 + fiveGSTrackingAreaIdentityList->elementNum;
    **stream = octet;
    (*stream)++;

    switch(fiveGSTrackingAreaIdentityList->listElementType){
        case NON_CONSECUTIVE_TAC_LIST_FOR_ONE_PLMN_OR_SNPN:{
            // mcc && mnc
            uint32_t tmpMcc = fiveGSTrackingAreaIdentityList->mcc;
            uint32_t tmpMnc = fiveGSTrackingAreaIdentityList->mnc;

            char mcc3 = (uint8_t)tmpMcc%10;
            tmpMcc/=10;
            char mcc2 = (uint8_t)tmpMcc%10;
            tmpMcc/=10;
            char mcc1 = (uint8_t)tmpMcc%10;

            char mnc1 = (uint8_t)tmpMnc%10;
            tmpMnc/=10;
            char mnc2 = (uint8_t)tmpMnc%10;
            tmpMnc/=10;
            char mnc3 = (uint8_t)tmpMnc%10;
            if(mnc3 == 0)
                mnc3 = (uint8_t)0x0F;

            char octet2 = mcc2;
            octet2 = (uint8_t)(octet2 << 4) + mcc1;
            **stream = octet2;
            (*stream)++;

            char octet3 = mnc3;
            octet3 = (octet3 << 4) + mcc3;
            **stream = octet3;
            (*stream)++;

            char octet4 = mnc1;
            octet4 = (octet4 << 4) + mnc2;
            **stream = octet4;
            (*stream)++;

            **stream = fiveGSTrackingAreaIdentityList->tai;
            (*stream)++;

            *(fiveGSTrackingAreaIdentityList->length) = *stream - fiveGSTrackingAreaIdentityList->length;
            break;
        }
        case CONSECUTIVE_TAC_LISTlist_FOR_ONE_PLMN_OR_SNPN:
            break;
        case TAC_LIST_FOR_DIFFERENT_PLMN:
            break;
        default:
            perror("ieFiveGSTrackingAreaIdentityListEncode Error !\n");break;
    }
}


void ieGPRSTimer2Encode(char **stream, struct GPRSTimer2 *gprsTimer){

    if(gprsTimer->ieId != 0x00){
        **stream = gprsTimer->ieId;
        (*stream)++;
    }

    **stream = *(gprsTimer->length);
    (*stream)++;

    **stream = gprsTimer->val;
    (*stream)++;

}



// feature
/*
    TODO：
    实现参见UERANSIM
*/
uint32_t IA_5g128aes_Calculate(char* data, uint32_t length){
    
    return 0xf20f114a;
}

/*
    TODO：
    补充case
*/
void secureMessageEncode(struct EncodeBuffer *encodeBuffer, struct SecureNasMessage *secureNasMessage){

    memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
    encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    char *start = encodeBuffer->loc;

    *(encodeBuffer->loc) = secureNasMessage->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;

    char octet = 0x00;
    octet = octet << 4 + secureNasMessage->securityHeaderType;
    *(encodeBuffer->loc) = octet;
    (encodeBuffer->loc)++;

    char* messageAuthenticationCodeOctet = encodeBuffer->loc;
    (encodeBuffer->loc)+=4;

    *(encodeBuffer->loc) = secureNasMessage->sequenceNumber;
    (encodeBuffer->loc)++;

    char* subMessageStart = encodeBuffer->loc;
    switch(secureNasMessage->messageType){
        case SECURITY_MODE_COMMAND:
            messageSecurityCommandEncode(encodeBuffer, (struct MessageSecurityModeCommand*)(secureNasMessage->plainNasMessage));break;
        case REGISTRATION_ACCEPT:
            messageRegistrationAcceptEncode(encodeBuffer, (struct MessageRegistrationAccept*)(secureNasMessage->plainNasMessage));break;
        default:
            perror("Error MessageType!\n");break;
    }
    encodeBuffer->len = (uint32_t)(encodeBuffer->loc - start);
    uint32_t subMessageLen = (uint32_t)(encodeBuffer->loc - subMessageStart);

    
    uint32_t authenticationCode = IA_5g128aes_Calculate(subMessageStart, subMessageLen);
    
    *messageAuthenticationCodeOctet = (uint8_t)((0xFF000000 & authenticationCode) >> 24);
    messageAuthenticationCodeOctet++;

    *messageAuthenticationCodeOctet = (uint8_t)((0x00FF0000 & authenticationCode) >> 16);
    messageAuthenticationCodeOctet++;

    *messageAuthenticationCodeOctet = (uint8_t)((0x0000FF00 & authenticationCode) >> 8);
    messageAuthenticationCodeOctet++;

    *messageAuthenticationCodeOctet = (uint8_t)(0x000000FF & authenticationCode);
}

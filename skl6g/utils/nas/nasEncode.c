#include"nasEncode.h"

// message Encode
void messageRegistrationRequesetEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationRequest *messageRegistrationRequeset){

    memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
    // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
    
    encodeBuffer->loc = &(encodeBuffer->buffer[0]);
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
    
    memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
    // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
    
    encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageAuthenticationRequest->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    // printf("start: %ul\n", start);
    // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
    
    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageAuthenticationRequest->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    // printf("%lx %ul\n", encodeBuffer->buffer[1], encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)AUTHENTICATION_REQUEST;
    (encodeBuffer->loc)++;
    // printf("%lx %ul\n", encodeBuffer->buffer[2], encodeBuffer->loc);

    char octet3 = 0x00;
    octet3 = octet3 << 4 + messageAuthenticationRequest->ngKSI;
    *(encodeBuffer->loc) = octet3;
    (encodeBuffer->loc)++;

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


// ieEncode

// 目前并不准确，仅仅是SUPI的编码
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
    **stream = UE_SECUTIRY_CAPABILITY;
    (*stream)++;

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
    **stream = MT_ABBA;
    (*stream)++;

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
    
    memcpy(*stream, &authenticationParameterRAND->rand1, sizeof(uint64_t));
    (*stream)+=4;

    memcpy(*stream, &authenticationParameterRAND->rand2, sizeof(uint64_t));
    (*stream)+=4;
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

    // AMF
    memcpy(*stream, &authenticationParameterAUTN->amf, sizeof(uint32_t));
    (*stream)+=2;

    // MAC
    memcpy(*stream, &authenticationParameterAUTN->mac, sizeof(uint64_t));
    (*stream)+=4;

    *tmplen = (uint8_t)(*stream - tmplen) - 1;
}


// TODO
void ieEAPMessageEncode(char** stream, struct EAPMessage *eapMessage){

}
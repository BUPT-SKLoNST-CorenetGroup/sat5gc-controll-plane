#include"nasMessage.h"
#include<string.h>


// ExtendedProtocolDiscriminator::MOBILITY_MANAGEMENT_MESSAGES
// securityHeaderType::NOT_PROTECTED
// messageType::REGISTRATION_REQUEST
// NasInformationElementId::FIVEGS_UPDATE_TYPE

// NasInformationElementId::FIVEG_MM_CAPABILITY
// NasInformationElementId::UE_SECUTIRY_CAPABILITY
// 


void messageRegistrationRequesetEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationRequest *messageRegistrationRequeset){

    memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
    printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
    encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageRegistrationRequeset->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("start: %ul\n", start);
    printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
    
    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageRegistrationRequeset->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[1], encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)REGISTRATION_REQUEST;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[2], encodeBuffer->loc);

    unsigned char octet3 = messageRegistrationRequeset->fiveGSRegistrationType;
    printf("%lx ", octet3);
    octet3 = (uint8_t)(octet3 << 4) + (uint8_t)messageRegistrationRequeset->ngKSI;
    printf("%lx\n", octet3);
    *(encodeBuffer->loc) = (uint8_t)octet3;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[3], encodeBuffer->loc);

    if(messageRegistrationRequeset->fivegsMobileId)
        ieFiveGSMobileIdentityEncode(encodeBuffer->loc, messageRegistrationRequeset->fivegsMobileId);

    if(messageRegistrationRequeset->fiveGMMCapability)
        ieFiveGMMCapabilityEncode(encodeBuffer->loc, messageRegistrationRequeset->fiveGMMCapability);
    
    if(messageRegistrationRequeset->ueSecurityCapability)
        ieUESecurityCapabilityEncode(encodeBuffer->loc, messageRegistrationRequeset->ueSecurityCapability);

    if(messageRegistrationRequeset->requestedNSSAI)
    ieNSSAIEncode(encodeBuffer->loc, messageRegistrationRequeset->requestedNSSAI);

    if(messageRegistrationRequeset->fiveGSUpdateType)
        ieFiveGSUpdateType(encodeBuffer->loc, messageRegistrationRequeset->fiveGSUpdateType);

    printf("%ul %ul\n", start, encodeBuffer->loc);
    encodeBuffer->len = (uint32_t)(encodeBuffer->loc - start);
}

// 目前并不准确，仅仅是SUPI的编码
void ieFiveGSMobileIdentityEncode(char* stream, struct FiveGSMobileIdentity *fivegsMobileId){
    
    // 如果ieId不为0，需要将其编码进来，此处暂时不存在
    *stream = fivegsMobileId->ieId;
    stream++;

    char* lenloc = stream;
    stream++;

    char octet2 = 0x00;
    octet2 += fivegsMobileId->supiFormat;
    octet2 = octet2 << 4 + fivegsMobileId->typeIdentity;
    *stream = octet2;
    stream++;

    // mcc && mnc
    uint32_t tmpMcc = fivegsMobileId->mcc;
    uint32_t tmpMnc = fivegsMobileId->mnc;

    char mcc3 = tmpMcc%10 - '0';
    tmpMcc/=10;
    char mcc2 = tmpMcc%10 - '0';
    tmpMcc/=10;
    char mcc1 = tmpMcc%10 - '0';

    char mnc3 = tmpMnc%10 - '0';
    tmpMnc/=10;
    char mnc2 = tmpMnc%10 - '0';
    tmpMnc/=10;
    char mnc1 = tmpMnc%10 - '0';
    if(mnc1 == 0)
        mnc1 = 0x0F;

    char octet3 = mcc2;
    octet3 = octet3 << 4 + mcc1;
    *stream = octet3;
    stream++;

    char octet4 = mnc3;
    octet4 = octet4 << 4 + mcc3;
    *stream = octet4;
    stream++;

    char octet5 = mnc2;
    octet5 = octet5 << 4 + mnc1;
    *stream = octet5;
    stream++;

    // Routing Indicator
    uint32_t tmpRi = fivegsMobileId->routingIndicator;
    char ri4 = tmpRi%10;
    tmpRi/=10;
    char ri3 = tmpRi%10;
    tmpRi/=10;
    char ri2 = tmpRi%10;
    tmpRi/=10;
    char ri1 = tmpRi%10;

    char octet6 = ri2;
    octet6 = octet6 << 4 + ri1;
    *stream = octet6;
    stream++;

    char octet7 = ri4;
    octet7 = octet7 << 4 + ri3;
    *stream = octet7;
    stream++;

    // protection Scheme
    char octet8 = 0x00;
    octet8 = octet8 << 4 + fivegsMobileId->protectionSchemeId;
    *stream = octet8;
    stream++;

    *stream = fivegsMobileId->homeNetworkPKI;
    stream++;

    // MSIN
    *stream = (uint8_t)((0x000000FF00000000 & fivegsMobileId->MSIN) >> 32);
    stream++;

    *stream = (uint8_t)((0x00000000FF000000 & fivegsMobileId->MSIN) >> 24);
    stream++;

    *stream = (uint8_t)((0x0000000000FF0000 & fivegsMobileId->MSIN) >> 16);
    stream++;
    
    *stream = (uint8_t)((0x000000000000FF00 & fivegsMobileId->MSIN) >> 8);
    stream++;

    *stream = (uint8_t)(0x00000000000000FF & fivegsMobileId->MSIN);
    stream++;

    *lenloc = (uint8_t)(stream - lenloc);
}

void ieFiveGMMCapabilityEncode(char* stream, struct FiveGMMCapability *fiveGMMCapability){
    *stream = fiveGMMCapability->ieId;
    stream++;

    uint8_t tmplen = *(fiveGMMCapability->length);
    *stream = tmplen;
    stream++;
    
    if(tmplen){
        *stream = fiveGMMCapability->capabilitySet1;
        stream++;
        tmplen--;
    }

    if(tmplen){
        *stream = fiveGMMCapability->capabilitySet2;
        stream++;
        tmplen--;
    }

    if(tmplen){
        *stream = fiveGMMCapability->capabilitySet3;
        stream++;
    }
}

void ieUESecurityCapabilityEncode(char* stream, struct UESecurityCapability *ueSecurityCapability){
    *stream = ueSecurityCapability->ieId;
    stream++;

    uint8_t tmplen = *(ueSecurityCapability->length);
    *stream = tmplen;
    stream++;
    
    if(tmplen){
        *stream = ueSecurityCapability->capabilitySet1;
        stream++;
        tmplen--;
    }

    if(tmplen){
        *stream = ueSecurityCapability->capabilitySet2;
        stream++;
        tmplen--;
    }

    if(tmplen){
        *stream = ueSecurityCapability->capabilitySet3;
        stream++;
    }
}

void ieNSSAIEncode(char* stream, struct NSSAI *requestedNSSAI){
    *stream = requestedNSSAI->ieId;
    stream++;

    char* lenloc = stream;
    stream++;

    *stream = requestedNSSAI->SST;
    stream++;

    *stream = (uint8_t)((0xFF0000 & requestedNSSAI->SST) >> 16);
    stream++;

    *stream = (uint8_t)((0x00FF00 & requestedNSSAI->SST) >> 8);
    stream++;

    *stream = (uint8_t)((0x0000FF & requestedNSSAI->SST));
    stream++;
}

void ieFiveGSUpdateType(char* stream, struct FiveGSUpdateType *fiveGSUpdateType){
    *stream = fiveGSUpdateType->ieId;
    stream++;

    uint8_t tmplen = *(fiveGSUpdateType->length);
    *stream = tmplen;
    stream++;
    
    *stream = fiveGSUpdateType->typeSet;
    stream++;
}
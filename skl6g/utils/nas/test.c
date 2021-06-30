#include"nasMessage.h"
#include<stdio.h>
#include<stdlib.h>
#include<unistd.h>

// 7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100
// 7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100

int main(int argc, char**argv){

    struct EncodeBuffer *encodeBuffer;
    encodeBuffer = calloc(1, sizeof(struct EncodeBuffer));
    
    struct MessageRegistrationRequest *messageRegistrationRequeset;
    messageRegistrationRequeset = calloc(1, sizeof(struct MessageRegistrationRequest));

    messageRegistrationRequeset->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
    messageRegistrationRequeset->securityHeaderType = NOT_PROTECTED;
    messageRegistrationRequeset->messageType = REGISTRATION_REQUEST;

    messageRegistrationRequeset->fiveGSRegistrationType = (uint8_t)0x09;
    messageRegistrationRequeset->ngKSI = (uint8_t)0x07;

    struct FiveGSMobileIdentity *fivegsMobileId;
    fivegsMobileId = calloc(1, sizeof(struct FiveGSMobileIdentity));
    fivegsMobileId->ieId = 0x00;
    fivegsMobileId->supiFormat = IMSI;
    fivegsMobileId->typeIdentity = SUCI;

    fivegsMobileId->mcc = (uint32_t)208;
    fivegsMobileId->mnc = (uint32_t)93;
    fivegsMobileId->routingIndicator = 0x0000;
    fivegsMobileId->protectionSchemeId = NULL_SCHEME;

    fivegsMobileId->homeNetworkPKI = 0x00;
    fivegsMobileId->MSIN = 0x0000000050;

    struct FiveGMMCapability *fiveGMMCapability;
    fiveGMMCapability = calloc(1, sizeof(struct FiveGMMCapability));
    fiveGMMCapability->length = calloc(1, sizeof(uint8_t));
    *fiveGMMCapability->length = 1;
    fiveGMMCapability->capabilitySet1 = 0x00;

    struct UESecurityCapability *ueSecurityCapability;
    ueSecurityCapability = calloc(1, sizeof(struct UESecurityCapability));
    ueSecurityCapability->length = calloc(1, sizeof(uint8_t));
    *ueSecurityCapability->length = 4;
    ueSecurityCapability->capabilitySet1 = 0xF0;
    ueSecurityCapability->capabilitySet2 = 0xF0;
    ueSecurityCapability->capabilitySet3 = 0xF0;
    ueSecurityCapability->capabilitySet4 = 0xF0;

    struct NSSAI *requestedNSSAI;
    requestedNSSAI = calloc(1, sizeof(struct UESecurityCapability));
    requestedNSSAI->length = calloc(1, sizeof(uint8_t));
    *requestedNSSAI->length = 5;
    requestedNSSAI->SST = (uint8_t)1;
    requestedNSSAI->SD = (uint32_t)66051;

    struct FiveGSUpdateType *fiveGSUpdateType;
    fiveGSUpdateType = calloc(1, sizeof(struct FiveGSUpdateType));
    fiveGSUpdateType->length = calloc(1, sizeof(uint8_t));
    *fiveGSUpdateType->length = 1;
    fiveGSUpdateType->typeSet = (uint8_t)0x00;


    messageRegistrationRequeset->fivegsMobileId = fivegsMobileId;
    messageRegistrationRequeset->fiveGMMCapability = fiveGMMCapability;
    messageRegistrationRequeset->ueSecurityCapability = ueSecurityCapability;
    messageRegistrationRequeset->requestedNSSAI = requestedNSSAI;
    messageRegistrationRequeset->fiveGSUpdateType = fiveGSUpdateType;

    messageRegistrationRequesetEncode(encodeBuffer, messageRegistrationRequeset);
    for(int i=0; i<encodeBuffer->len; i++){
        printf("%.2lx", (uint8_t)encodeBuffer->buffer[i]);
    }

    free(fivegsMobileId);
    free(fiveGMMCapability);
    free(ueSecurityCapability);
    free(requestedNSSAI);
    free(fiveGSUpdateType);
    free(messageRegistrationRequeset);
    free(encodeBuffer);

    return 0;
}
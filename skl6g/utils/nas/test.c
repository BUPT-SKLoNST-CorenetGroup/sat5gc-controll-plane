#include"nasMessage.h"
#include<stdio.h>
#include<stdlib.h>
#include<unistd.h>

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

    fivegsMobileId->mcc = 208;
    fivegsMobileId->mnc = 93;
    fivegsMobileId->routingIndicator = 0x0000;
    fivegsMobileId->protectionSchemeId = NULL_SCHEME;

    fivegsMobileId->homeNetworkPKI = 0x00;
    fivegsMobileId->MSIN = 0x0000000005;

    messageRegistrationRequeset->fivegsMobileId = fivegsMobileId;

    messageRegistrationRequesetEncode(encodeBuffer, messageRegistrationRequeset);
    for(int i=0; i<20; i++){
        printf("%.2x", encodeBuffer->buffer[i]);
    }

    free(fivegsMobileId);
    free(messageRegistrationRequeset);
    free(encodeBuffer);

    return 0;
}
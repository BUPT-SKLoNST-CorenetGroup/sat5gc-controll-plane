#include"nasEncode.h"
#include<stdio.h>
#include<stdlib.h>
#include<unistd.h>

// 7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100
// 7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100

int main(int argc, char**argv){

    struct EncodeBuffer *encodeBuffer;
    encodeBuffer = calloc(1, sizeof(struct EncodeBuffer));
    
    /**
     * registration request encode 
    */
    // struct MessageRegistrationRequest *messageRegistrationRequeset;
    // messageRegistrationRequeset = calloc(1, sizeof(struct MessageRegistrationRequest));

    // messageRegistrationRequeset->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
    // messageRegistrationRequeset->securityHeaderType = NOT_PROTECTED;
    // messageRegistrationRequeset->messageType = REGISTRATION_REQUEST;

    // messageRegistrationRequeset->fiveGSRegistrationType = (uint8_t)0x09;
    // messageRegistrationRequeset->ngKSI = (uint8_t)0x07;

    // struct FiveGSMobileIdentity *fivegsMobileId;
    // fivegsMobileId = calloc(1, sizeof(struct FiveGSMobileIdentity));
    // fivegsMobileId->ieId = 0x00;
    // fivegsMobileId->supiFormat = IMSI;
    // fivegsMobileId->typeIdentity = SUCI;

    // fivegsMobileId->mcc = (uint32_t)208;
    // fivegsMobileId->mnc = (uint32_t)93;
    // fivegsMobileId->routingIndicator = 0x0000;
    // fivegsMobileId->protectionSchemeId = NULL_SCHEME;

    // fivegsMobileId->homeNetworkPKI = 0x00;
    // fivegsMobileId->MSIN = 0x0000000050;

    // struct FiveGMMCapability *fiveGMMCapability;
    // fiveGMMCapability = calloc(1, sizeof(struct FiveGMMCapability));
    // fiveGMMCapability->length = calloc(1, sizeof(uint8_t));
    // *fiveGMMCapability->length = 1;
    // fiveGMMCapability->capabilitySet1 = 0x00;

    // struct UESecurityCapability *ueSecurityCapability;
    // ueSecurityCapability = calloc(1, sizeof(struct UESecurityCapability));
    // ueSecurityCapability->length = calloc(1, sizeof(uint8_t));
    // *ueSecurityCapability->length = 4;
    // ueSecurityCapability->capabilitySet1 = 0xF0;
    // ueSecurityCapability->capabilitySet2 = 0xF0;
    // ueSecurityCapability->capabilitySet3 = 0xF0;
    // ueSecurityCapability->capabilitySet4 = 0xF0;

    // struct NSSAI *requestedNSSAI;
    // requestedNSSAI = calloc(1, sizeof(struct UESecurityCapability));
    // requestedNSSAI->length = calloc(1, sizeof(uint8_t));
    // *requestedNSSAI->length = 5;
    // requestedNSSAI->SST = (uint8_t)1;
    // requestedNSSAI->SD = (uint32_t)0x10203;

    // struct FiveGSUpdateType *fiveGSUpdateType;
    // fiveGSUpdateType = calloc(1, sizeof(struct FiveGSUpdateType));
    // fiveGSUpdateType->length = calloc(1, sizeof(uint8_t));
    // *fiveGSUpdateType->length = 1;
    // fiveGSUpdateType->typeSet = (uint8_t)0x00;


    // messageRegistrationRequeset->fivegsMobileId = fivegsMobileId;
    // messageRegistrationRequeset->fiveGMMCapability = fiveGMMCapability;
    // messageRegistrationRequeset->ueSecurityCapability = ueSecurityCapability;
    // messageRegistrationRequeset->requestedNSSAI = requestedNSSAI;
    // messageRegistrationRequeset->fiveGSUpdateType = fiveGSUpdateType;

    // messageRegistrationRequesetEncode(encodeBuffer, messageRegistrationRequeset);
    // printf("%lu\n", encodeBuffer->len);
    // for(int i=0; i<encodeBuffer->len; i++){
    //     printf("%.2lx ", (uint8_t)encodeBuffer->buffer[i]);
    // }

    // free(fivegsMobileId);
    // free(fiveGMMCapability);
    // free(ueSecurityCapability);
    // free(requestedNSSAI);
    // free(fiveGSUpdateType);
    // free(messageRegistrationRequeset);
    // free(encodeBuffer);

    /**
     * authentication request encode 
     * 7e00560002000021a78e3f8e04feaa84723299f140bc56d32010e880178ec35780001f6869dd87f7479e
     * 7e00560002000021a78e3f8e04feaa84723299f140bc56d32000e880178ec35700001f6869dd87f7479e
     * 
    */
    // struct MessageAuthenticationRequest *messageAuthenticationRequest;
    // messageAuthenticationRequest = calloc(1, sizeof(struct MessageAuthenticationRequest));
    // messageAuthenticationRequest->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
    // messageAuthenticationRequest->securityHeaderType = NOT_PROTECTED;
    // messageAuthenticationRequest->messageType = AUTHENTICATION_REQUEST;
    // messageAuthenticationRequest->ngKSI = 0x00;

    // struct ABBA *abba;
    // abba = calloc(1, sizeof(abba));
    // abba->ieId = 0x00;
    // abba->length = calloc(1, sizeof(uint8_t));
    // *(abba->length) = 2;
    // abba->abba = 0x0000;

    // struct AuthenticationParameterRAND *authenticationParameterRAND;
    // authenticationParameterRAND = calloc(1, sizeof(struct AuthenticationParameterRAND));
    // authenticationParameterRAND->ieId = AUTHENTICATION_PARAMETER_RAND;
    // authenticationParameterRAND->rand1 = 0xa78e3f8e04feaa84;
    // authenticationParameterRAND->rand2 = 0x723299f140bc56d3;

    // struct AuthenticationParameterAUTN *authenticationParameterAUTN;
    // authenticationParameterAUTN = calloc(1, sizeof(struct AuthenticationParameterAUTN));
    // authenticationParameterAUTN->ieId = AUTHENTICATION_PARAMETER_AUTN;
    // authenticationParameterAUTN->length = calloc(1, sizeof(uint8_t));
    // *(authenticationParameterAUTN)->length = 0x10;
    // authenticationParameterAUTN->sqnXorAk = 0xe880178ec357;
    // authenticationParameterAUTN->amf = 0x8000;
    // authenticationParameterAUTN->mac = 0x1f6869dd87f7479e;

    // messageAuthenticationRequest->abba = abba;
    // messageAuthenticationRequest->authenticationParameterAUTN = authenticationParameterAUTN;
    // messageAuthenticationRequest->authenticationParameterRAND = authenticationParameterRAND;

    // messageAuthenticationRequestEncode(encodeBuffer, messageAuthenticationRequest);
    // printf("%lu\n", encodeBuffer->len);
    // for(int i=0; i<encodeBuffer->len; i++){
    //     printf("%.2lx", (uint8_t)encodeBuffer->buffer[i]);
    // }

    // free(authenticationParameterRAND);
    // free(authenticationParameterAUTN);
    // free(abba);
    // free(messageAuthenticationRequest);
    // free(encodeBuffer);


    /**
     * security command encode 
     * 7e03f20f114a007e005d020004f0f0f0f0e1360100
     * 7e00f20f114a007e005d020004f0f0f0f0e1360100
    */
    struct SecureNasMessage *secureMessage;
    secureMessage = calloc(1, sizeof(struct SecureNasMessage));
    
    secureMessage->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
    secureMessage->securityHeaderType = INTEGRITY_PROTECTED_WITH_NEW_SECURITY_CONTEXT;
    secureMessage->sequenceNumber = 0x00;
    secureMessage->messageType = SECURITY_MODE_COMMAND;

    struct MessageSecurityModeCommand *messageSecurityModeCommand;
    messageSecurityModeCommand = calloc(1, sizeof(struct MessageSecurityModeCommand));

    messageSecurityModeCommand->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
    messageSecurityModeCommand->securityHeaderType = NOT_PROTECTED;
    messageSecurityModeCommand->messageType = SECURITY_MODE_COMMAND;
    
    struct NasSecurityAlgorithms *selectedNasSecurityAlgorithm;
    selectedNasSecurityAlgorithm = calloc(1, sizeof(struct NasSecurityAlgorithms));
    selectedNasSecurityAlgorithm->ieId = 0x00;
    selectedNasSecurityAlgorithm->caAlgorithm = 0x00;
    selectedNasSecurityAlgorithm->iaAlgorithm = 0x02;
    messageSecurityModeCommand->selectedNasSecurityAlgorithm = selectedNasSecurityAlgorithm;

    messageSecurityModeCommand->ngSKI = 0x00;

    struct UESecurityCapability *ueSecurityCapability;
    ueSecurityCapability = calloc(1, sizeof(struct UESecurityCapability));
    ueSecurityCapability->ieId = 0x00;
    ueSecurityCapability->length = calloc(1, sizeof(uint8_t));
    *(ueSecurityCapability->length) = 0x04;
    ueSecurityCapability->capabilitySet1 = 0xF0;
    ueSecurityCapability->capabilitySet2 = 0xF0;
    ueSecurityCapability->capabilitySet3 = 0xF0;
    ueSecurityCapability->capabilitySet4 = 0xF0;
    messageSecurityModeCommand->replayedUESecurityCapability = ueSecurityCapability;

    struct IMEISVRequest *imeiSV;
    imeiSV = calloc(1, sizeof(struct IMEISVRequest));
    imeiSV->ieId = 0x0E;
    imeiSV->requestContent = 0x01;
    messageSecurityModeCommand->imeisvRequest = imeiSV;

    struct Additional5gSecurityInformation *addtionalSecurityInformation;
    addtionalSecurityInformation = calloc(1, sizeof(struct Additional5gSecurityInformation));
    addtionalSecurityInformation->ieId = 0x36;
    addtionalSecurityInformation->length = calloc(1, sizeof(uint8_t));
    *(addtionalSecurityInformation->length) = 0x01;
    addtionalSecurityInformation->RinmrAndHdp = 0x00;
    messageSecurityModeCommand->additional5gSecurityInformation = addtionalSecurityInformation;

    secureMessage->messageType = SECURITY_MODE_COMMAND;
    secureMessage->plainNasMessage = (void*) messageSecurityModeCommand;

    secureMessageEncode(encodeBuffer, secureMessage);
    fprintf(stderr, "%lu\n", encodeBuffer->len);
    for(int i=0; i<encodeBuffer->len; i++){
        printf("%.2lx", (uint8_t)encodeBuffer->buffer[i]);
    }

    free(addtionalSecurityInformation);
    free(imeiSV);
    free(ueSecurityCapability);
    free(selectedNasSecurityAlgorithm);
    free(messageSecurityModeCommand);
    free(secureMessage);
    free(encodeBuffer);

    /**
     * Registration Accept
     * 7e0243b81cd7017e0042010177000b0202f839cafe000000000154070002f839000001150504010102035e010616012c
     * 
    */

    return 0;
}
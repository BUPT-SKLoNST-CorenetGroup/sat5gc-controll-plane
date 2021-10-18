//#include"nasEncode.h"
//#include"nasDecode.h"
//#include "nasEncode.h"
//#include<stdio.h>
//#include<stdlib.h>
//#include<unistd.h>
//
//// 7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100
//// 7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100
//
//int main(){
//     struct EncodeBuffer *encodeBuffer;
//     encodeBuffer = calloc(1, sizeof(struct EncodeBuffer));
//
//    /**
//     * registration request encode
//    */
//    /*
//    struct MessageRegistrationRequest *messageRegistrationRequeset;
//     messageRegistrationRequeset = calloc(1, sizeof(struct MessageRegistrationRequest));
//
//     messageRegistrationRequeset->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
//     messageRegistrationRequeset->securityHeaderType = NOT_PROTECTED;
//     messageRegistrationRequeset->messageType = REGISTRATION_REQUEST;
//
//     messageRegistrationRequeset->fiveGSRegistrationType = (uint8_t)0x09;
//     messageRegistrationRequeset->ngKSI = (uint8_t)0x07;
//
//     struct FiveGSMobileIdentity *fivegsMobileId;
//     fivegsMobileId = calloc(1, sizeof(struct FiveGSMobileIdentity));
//     fivegsMobileId->ieId = 0x00;
//     fivegsMobileId->supiFormat = IMSI;
//     fivegsMobileId->typeIdentity = SUCI;
//
//     fivegsMobileId->mcc = (uint32_t)208;
//     fivegsMobileId->mnc = (uint32_t)93;
//     fivegsMobileId->routingIndicator = 0x0000;
//     fivegsMobileId->protectionSchemeId = NULL_SCHEME;
//
//     fivegsMobileId->homeNetworkPKI = 0x00;
//     fivegsMobileId->MSIN = 0x0000000050;
//
//     struct FiveGMMCapability *fiveGMMCapability;
//     fiveGMMCapability = calloc(1, sizeof(struct FiveGMMCapability));
//     fiveGMMCapability->length = calloc(1, sizeof(uint8_t));
//     *fiveGMMCapability->length = 1;
//     fiveGMMCapability->capabilitySet1 = 0x00;
//
//     struct UESecurityCapability *ueSecurityCapability;
//     ueSecurityCapability = calloc(1, sizeof(struct UESecurityCapability));
//     ueSecurityCapability->length = calloc(1, sizeof(uint8_t));
//     *ueSecurityCapability->length = 4;
//     ueSecurityCapability->capabilitySet1 = 0xF0;
//     ueSecurityCapability->capabilitySet2 = 0xF0;
//     ueSecurityCapability->capabilitySet3 = 0xF0;
//     ueSecurityCapability->capabilitySet4 = 0xF0;
//
//     struct NSSAI *requestedNSSAI;
//     requestedNSSAI = calloc(1, sizeof(struct UESecurityCapability));
//     requestedNSSAI->length = calloc(1, sizeof(uint8_t));
//     *requestedNSSAI->length = 5;
//     requestedNSSAI->S_length = 0x04;
//     requestedNSSAI->SSNASI = 0x01010203;
//
//
//     struct FiveGSUpdateType *fiveGSUpdateType;
//     fiveGSUpdateType = calloc(1, sizeof(struct FiveGSUpdateType));
//     fiveGSUpdateType->length = calloc(1, sizeof(uint8_t));
//     *fiveGSUpdateType->length = 1;
//     fiveGSUpdateType->typeSet = (uint8_t)0x00;
//
//
//     messageRegistrationRequeset->fivegsMobileId = fivegsMobileId;
//     messageRegistrationRequeset->fiveGMMCapability = fiveGMMCapability;
//     messageRegistrationRequeset->ueSecurityCapability = ueSecurityCapability;
//     messageRegistrationRequeset->requestedNSSAI = requestedNSSAI;
//     messageRegistrationRequeset->fiveGSUpdateType = fiveGSUpdateType;
//
//     messageRegistrationRequestEncode(encodeBuffer, messageRegistrationRequeset);
//     printf("%lu\n", encodeBuffer->len);
//     for(int i=0; i<encodeBuffer->len; i++){
//         printf("%.2lx ", (uint8_t)encodeBuffer->buffer[i]);
//         printf("hello");
//     }
//
//     free(fivegsMobileId);
//     free(fiveGMMCapability);
//     free(ueSecurityCapability);
//     free(requestedNSSAI);
//     free(fiveGSUpdateType);
//     free(messageRegistrationRequeset);
//     free(encodeBuffer);*/
//    /**
//     * authentication request encode
//     * 7e00560002000021a78e3f8e04feaa84723299f140bc56d32010e880178ec35780001f6869dd87f7479e
//     * 7e00560002000021a78e3f8e04feaa84723299f140bc56d32010e880178ec35780001f6869dd87f7479e
//     *
//     *
//    */
//    struct MessageAuthenticationRequest *messageAuthenticationRequest;
//     messageAuthenticationRequest = calloc(1, sizeof(struct MessageAuthenticationRequest));
//     messageAuthenticationRequest->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
//     messageAuthenticationRequest->securityHeaderType = NOT_PROTECTED;
//     messageAuthenticationRequest->messageType = AUTHENTICATION_REQUEST;
//     messageAuthenticationRequest->ngKSI = 0x00;
//
//     struct ABBA *abba;
//     abba = calloc(1, sizeof(abba));
//     abba->ieId = 0x00;
//     abba->length = calloc(1, sizeof(uint8_t));
//     *(abba->length) = 2;
//     abba->abba = 0x0000;
//
//     struct AuthenticationParameterRAND *authenticationParameterRAND;
//     authenticationParameterRAND = calloc(1, sizeof(struct AuthenticationParameterRAND));
//     authenticationParameterRAND->ieId = AUTHENTICATION_PARAMETER_RAND;
//     authenticationParameterRAND->rand1 = 0xa78e3f8e04feaa84;
//     authenticationParameterRAND->rand2 = 0x723299f140bc56d3;
//
//     struct AuthenticationParameterAUTN *authenticationParameterAUTN;
//     authenticationParameterAUTN = calloc(1, sizeof(struct AuthenticationParameterAUTN));
//     authenticationParameterAUTN->ieId = AUTHENTICATION_PARAMETER_AUTN;
//     authenticationParameterAUTN->length = calloc(1, sizeof(uint8_t));
//     *(authenticationParameterAUTN)->length = 0x10;
//     authenticationParameterAUTN->sqnXorAk = 0xe880178ec357;
//     authenticationParameterAUTN->amf = 0x8000;
//     authenticationParameterAUTN->mac = 0x1f6869dd87f7479e;
//
//     messageAuthenticationRequest->abba = abba;
//     messageAuthenticationRequest->authenticationParameterAUTN = authenticationParameterAUTN;
//     messageAuthenticationRequest->authenticationParameterRAND = authenticationParameterRAND;
//
//     messageAuthenticationRequestEncode(encodeBuffer, messageAuthenticationRequest);
//     printf("%lu\n", encodeBuffer->len);
//     for(int i=0; i<encodeBuffer->len; i++){
//         printf("%.2lx", (uint8_t)encodeBuffer->buffer[i]);
//    }
//
//     free(authenticationParameterRAND);
//     free(authenticationParameterAUTN);
//     free(abba);
//     free(messageAuthenticationRequest);
//     free(encodeBuffer);
//
//
//    /**
//     * security command encode
//     * 7e03f20f114a007e005d020004f0f0f0f0e1360100
//     * 7e00f20f114a007e005d020004f0f0f0f0e1360100
//    */
//    /* struct SecureNasMessage *secureMessage;
//    secureMessage = calloc(1, sizeof(struct SecureNasMessage));
//
//    secureMessage->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
//    secureMessage->securityHeaderType = INTEGRITY_PROTECTED_WITH_NEW_SECURITY_CONTEXT;
//    secureMessage->sequenceNumber = 0x00;
//    secureMessage->messageType = SECURITY_MODE_COMMAND;
//
//    struct MessageSecurityModeCommand *messageSecurityModeCommand;
//    messageSecurityModeCommand = calloc(1, sizeof(struct MessageSecurityModeCommand));
//
//    messageSecurityModeCommand->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
//    messageSecurityModeCommand->securityHeaderType = NOT_PROTECTED;
//    messageSecurityModeCommand->messageType = SECURITY_MODE_COMMAND;
//
//    struct NasSecurityAlgorithms *selectedNasSecurityAlgorithm;
//    selectedNasSecurityAlgorithm = calloc(1, sizeof(struct NasSecurityAlgorithms));
//    selectedNasSecurityAlgorithm->ieId = 0x00;
//    selectedNasSecurityAlgorithm->caAlgorithm = 0x00;
//    selectedNasSecurityAlgorithm->iaAlgorithm = 0x02;
//    messageSecurityModeCommand->selectedNasSecurityAlgorithm = selectedNasSecurityAlgorithm;
//
//    messageSecurityModeCommand->ngSKI = 0x00;
//
//    struct UESecurityCapability *ueSecurityCapability;
//    ueSecurityCapability = calloc(1, sizeof(struct UESecurityCapability));
//    ueSecurityCapability->ieId = 0x00;
//    ueSecurityCapability->length = calloc(1, sizeof(uint8_t));
//    *(ueSecurityCapability->length) = 0x04;
//    ueSecurityCapability->capabilitySet1 = 0xF0;
//    ueSecurityCapability->capabilitySet2 = 0xF0;
//    ueSecurityCapability->capabilitySet3 = 0xF0;
//    ueSecurityCapability->capabilitySet4 = 0xF0;
//    messageSecurityModeCommand->replayedUESecurityCapability = ueSecurityCapability;
//
//    struct IMEISVRequest *imeiSV;
//    imeiSV = calloc(1, sizeof(struct IMEISVRequest));
//    imeiSV->ieId = 0x0E;
//    imeiSV->requestContent = 0x01;
//    messageSecurityModeCommand->imeisvRequest = imeiSV;
//
//    struct Additional5gSecurityInformation *addtionalSecurityInformation;
//    addtionalSecurityInformation = calloc(1, sizeof(struct Additional5gSecurityInformation));
//    addtionalSecurityInformation->ieId = 0x36;
//    addtionalSecurityInformation->length = calloc(1, sizeof(uint8_t));
//    *(addtionalSecurityInformation->length) = 0x01;
//    addtionalSecurityInformation->RinmrAndHdp = 0x00;
//    messageSecurityModeCommand->additional5gSecurityInformation = addtionalSecurityInformation;
//
//    secureMessage->messageType = SECURITY_MODE_COMMAND;
//    secureMessage->plainNasMessage = (void*) messageSecurityModeCommand;
//
//    secureMessageEncode(encodeBuffer, secureMessage);
//    fprintf(stderr, "%lu\n", encodeBuffer->len);
//    for(int i=0; i<encodeBuffer->len; i++){
//        printf("%.2lx", (uint8_t)encodeBuffer->buffer[i]);
//    }
//
//    free(addtionalSecurityInformation);
//    free(imeiSV);
//    free(ueSecurityCapability);
//    free(selectedNasSecurityAlgorithm);
//    free(messageSecurityModeCommand);
//    free(secureMessage);
//    free(encodeBuffer);
// */
//    /**
//     * Registration Accept
//     * 7e0243b81cd7017e0042010177000b0202f839cafe000000000154070002f839000001150504010102035e010616012c
//     * 7e0243b81cd7017e0042010177000b0202f839cafe000000000154070002f839000001150504010102035e010616012c
//    */
//   /* struct SecureNasMessage *secureMessage;
//   secureMessage = calloc(1,sizeof(struct SecureNasMessage));
//   secureMessage->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
//   secureMessage->securityHeaderType = INTEGRITY_PROTECTED_AND_CIPHERED;
//   secureMessage->sequenceNumber = 0x01;
//   secureMessage->messageAuthenticationCode = 0x43b81cd7;
//   secureMessage->messageType = REGISTRATION_ACCEPT;
//
//   struct MessageRegistrationAccept *messageRegistrationAccpet;
//   messageRegistrationAccpet = calloc(1,sizeof(struct MessageRegistrationAccept));
//   messageRegistrationAccpet->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
//   messageRegistrationAccpet->securityHeaderType = NOT_PROTECTED;
//   messageRegistrationAccpet->messageType = REGISTRATION_ACCEPT;
//
//   struct FiveGSRegistrationResult *fivegsRegistrationResult;
//   fivegsRegistrationResult = calloc(1,sizeof(struct FiveGSRegistrationResult));
//   fivegsRegistrationResult->ieId = 0x00;
//   fivegsRegistrationResult->length = calloc(1,sizeof(uint8_t));
//   *(fivegsRegistrationResult->length) = 0x01;
//   fivegsRegistrationResult->smsstatus = SMS_NOT_ALLOWED;
//   fivegsRegistrationResult->resultVal = 0x01;
//   messageRegistrationAccpet->fiveGSRegistrationResult = fivegsRegistrationResult;
//
//
//   struct FiveGSMobileIdentity *fivegsMobileIdentity;
//   fivegsMobileIdentity = calloc(1,sizeof(struct FiveGSMobileIdentity));
//   fivegsMobileIdentity->ieId = 0x77;
//   fivegsMobileIdentity->length = calloc(1,sizeof(uint8_t));
//   *(fivegsMobileIdentity->length) = 0x0b;
//   fivegsMobileIdentity->mcc = 0x02f8;
//   fivegsMobileIdentity->mnc = 0xf839;
//   fivegsMobileIdentity->typeIdentity = FIVEG_GUTI;
//   fivegsMobileIdentity->amfRegionID = 0xca;
//   fivegsMobileIdentity->amfSetID = 0xfe00;
//   fivegsMobileIdentity->amfPointer = 0x00;
//   fivegsMobileIdentity->fivegTMSI = 0x00000001;
//   messageRegistrationAccpet->fiveG_GUTI = fivegsMobileIdentity;
//
//   struct FiveGSTrackingAreaIdentityList *fivegsTrackingAreaIdentityList;
//   fivegsTrackingAreaIdentityList = calloc(1,sizeof(struct FiveGSTrackingAreaIdentityList));
//   fivegsTrackingAreaIdentityList->ieId = 0x54;
//   fivegsTrackingAreaIdentityList->length = calloc(1,sizeof(uint8_t));
//   *(fivegsTrackingAreaIdentityList->length) = 0x07;
//   fivegsTrackingAreaIdentityList->listElementType = NON_CONSECUTIVE_TAC_LIST_FOR_ONE_PLMN_OR_SNPN;
//   fivegsTrackingAreaIdentityList->elementNum = 0x00;
//   fivegsTrackingAreaIdentityList->mcc = 0x02f8;
//   fivegsTrackingAreaIdentityList->mnc = 0xf839;
//   fivegsTrackingAreaIdentityList->tai = 0x00000001;
//   messageRegistrationAccpet->TAIlist = fivegsTrackingAreaIdentityList;
//
//   struct NSSAI *nssai;
//   nssai = calloc(1,sizeof(struct NSSAI));
//   nssai->ieId = 0x15;
//   nssai->length = calloc(1,sizeof(uint8_t));
//   *(nssai->length) = 0x05;
//   nssai->S_length = 0x04;
//   nssai->SSNASI = 0x01010203;
//   //nssai->SST = 0x01;
//   messageRegistrationAccpet->selecedNSSAI = nssai;
//
//   struct GPRSTimer2 *gprsTimer502;
//   gprsTimer502 = calloc(1,sizeof(struct GPRSTimer2));
//   gprsTimer502->ieId = 0x16;
//   gprsTimer502->length = calloc(1,sizeof(uint8_t));
//   *(gprsTimer502->length) = 0x01;
//   gprsTimer502->val = 0x2c;
//   messageRegistrationAccpet->T3502 = gprsTimer502;
//
//   struct GPRSTimer2 *gprsTimer512;
//   gprsTimer512 = calloc(1,sizeof(struct GPRSTimer2));
//   gprsTimer512->ieId = 0x5e;
//   gprsTimer512->length = calloc(1,sizeof(uint8_t));
//   *(gprsTimer512->length) = 0x01;
//   gprsTimer512->val = 0x06;
//   messageRegistrationAccpet->T3512 = gprsTimer512;
//
//   secureMessage->plainNasMessage = (void*) messageRegistrationAccpet;
//   secureMessageEncode(encodeBuffer, secureMessage);
//
//   fprintf(stderr, "%lu\n", encodeBuffer->len);
//   for(int i=0;i<encodeBuffer->len;i++){
//       printf("%.2lx",(uint8_t)encodeBuffer->buffer[i]);
//   }
//
//   free(gprsTimer512);
//   free(gprsTimer502);
//   free(nssai);
//   free(fivegsTrackingAreaIdentityList);
//   free(fivegsMobileIdentity);
//   free(fivegsRegistrationResult);
//   free(messageRegistrationAccpet);
//   free(secureMessage);
//   free(encodeBuffer); */
//
///*
//    struct EncodeBuffer encodebuffer;
//    encodebuffer.loc = &encodebuffer;
//    char *head = &encodebuffer;
//    *(encodebuffer.loc) = 0x7e;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x04;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xa6;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf6;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x85;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xef;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x7e;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x5e;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x77;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x09;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x45;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x73;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x80;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x61;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x21;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x85;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x61;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x51;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf1;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x71;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x26;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x7e;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x41;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x79;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x0d;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x02;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf8;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x39;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x50;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x10;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x2e;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x04;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf0;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf0;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf0;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf0;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x2f;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x05;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x04;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x02;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x03;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x53;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    encodebuffer.len = 63;
//    encodebuffer.loc = head;
//    struct DecodeStruct decodeResult;
//    // int i = 0;
//    // for( i = 0; i < encodebuffer.len; i ++)
//    //     printf("%.2lx", (uint8_t)encodebuffer.buffer[i]);
//    nasMessageDecode(&encodebuffer,&decodeResult);
//    return 0;
//    */
//
//
//   /**
//    * PDU Session Establishment Accept
//    * 7e02331fd6b9027e00680100452e0101c211000901000631310101ff09060103e80103e859322905013c3c00012204010102037900060920410101097b000880000d0408080808250908696e7465726e65741201
//    * 7e02331fd6b9027e00680100452e0101c211000901000631310101ff09060103e80103e859322905013c3c00012204010102037900060920410101097b000880000d0408080808250908696e7465726e65741201
//    * 7e02331fd6b9027e00680100452e0101c211000901000631310101ff09060103e80103e859322905013c3c00012204010102037900060920410101097b000880000d0408080808250908696e7465726e65741201
//    */
//   /*
//   struct SecureNasMessage *secureMessage;
//   secureMessage = calloc(1,sizeof(struct SecureNasMessage));
//   secureMessage->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
//   secureMessage->securityHeaderType = INTEGRITY_PROTECTED_AND_CIPHERED;
//   secureMessage->sequenceNumber = 0x02;
//   secureMessage->messageType = PDU_SESSION_ESTABLISHMENT_ACCEPT;
//
//
//   struct MessageDLNASTransport *messagePDUSessionEstablishmentAccept;
//   messagePDUSessionEstablishmentAccept = calloc(1,sizeof(struct MessageDLNASTransport));
//   messagePDUSessionEstablishmentAccept->extendedProtocolDiscriminator = MOBILITY_MANAGEMENT_MESSAGES;
//   messagePDUSessionEstablishmentAccept->securityHeaderType = NOT_PROTECTED;
//   messagePDUSessionEstablishmentAccept->messageType = DL_NAS_TRANSPORT;
//   messagePDUSessionEstablishmentAccept->payloadContainerType = N1_SM_INFORMATION;
//
//   struct PayloadContainer *payloadContainer;
//   payloadContainer = calloc(1,sizeof(struct PayloadContainer));
//   payloadContainer->length = 0x45;
//    printf("log out payloadContainer\n");
//
//   struct MessagePDUSessionEstablishmentAccept *containerPDUSessionEstablishmentAccept;
//   containerPDUSessionEstablishmentAccept = calloc(1,sizeof(struct MessagePDUSessionEstablishmentAccept));
//   containerPDUSessionEstablishmentAccept->extendedProtocolDiscriminator = SESSION_MANAGEMENT_MESSAGES;
//   containerPDUSessionEstablishmentAccept->pduSessionID = 0x01;
//   containerPDUSessionEstablishmentAccept->pti = 0x01;
//   containerPDUSessionEstablishmentAccept->messageType = PDU_SESSION_ESTABLISHMENT_ACCEPT;
//   containerPDUSessionEstablishmentAccept->sscModeValue = SSC1;
//     printf("log out containerPDUSessionEstablishmentAccept\n");
//
//   struct PDUSessionType *pduSessionType;
//   pduSessionType = calloc(1,sizeof(struct PDUSessionType));
//   pduSessionType->pduSessionTypeValue = IPV4;
//    printf("log out pduSessionType\n");
//
//   struct AuthorizedQoSRules *authorizedQoSRules;
//   authorizedQoSRules = calloc(1,sizeof(struct AuthorizedQoSRules));
//   authorizedQoSRules->length = 0x09;
//   printf("log out authorizedQoSRules\n");
//
//   struct QoSRules *qosRules;
//   qosRules = calloc(1,sizeof(struct QoSRules));
//   qosRules->qosRuleIdentifier = 0x01;
//   qosRules->length = 0x06;
//   qosRules->ruleOperationCode = CREATE_NEW_QoS_RULE;
//   qosRules->dqr = THE_DEFAULT_QoS_RULE;
//   qosRules->numberPacketFilters = 0x01;
//   qosRules->QoSRulePrecedence = 0xff;
//   qosRules->segeretion = SEGERETION_NOT_REQUESTED;
//   qosRules->qfi = QFI9;
//    printf("log out qosRules\n");
//
//   struct PacketFilter *packetfilter;
//   packetfilter = calloc(1,sizeof(struct PacketFilter));
//   packetfilter->packetFilterDirection = BIDIRECTIONAL;
//   packetfilter->packetFilterIdentifier = 0x01;
//   packetfilter->length = 0x01;
//   packetfilter->packetFilterComponent = MATCH_ALL_TYPE;
//
//   qosRules->packetfilter = packetfilter;
//   authorizedQoSRules->qosRules = qosRules;
//    printf("log out qosRulesEND\n");
//
//   struct SessionAMBR *sessionAMBR;
//   sessionAMBR = calloc(1,sizeof(struct SessionAMBR));
//   sessionAMBR->length = 0x06;
//   sessionAMBR->unitDownlink = VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1KBPS;
//   sessionAMBR->sessionAMBRDownlink = 0x03e8;
//   sessionAMBR->unitUplink = VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1KBPS;
//   sessionAMBR->sessionAMBRUplink = 0x03e8;
//    printf("log out sessionAMBR\n");
//
//   struct FiveGSMCause *fivegsmcause;
//   fivegsmcause = calloc(1,sizeof(struct FiveGSMCause));
//   fivegsmcause->fiveGSMCIEI = 0x59;
//   fivegsmcause->fiveG_SMCause = SMC_PDU_SESSION_TYPE_IPV4_ONLY_ALLOWED;
//    printf("log out fivegsmcause\n");
//
//   struct PDUAddress *pduAddress;
//   pduAddress = calloc(1,sizeof(struct PDUAddress));
//   pduAddress->pduAddressIEI = 0x29;
//   pduAddress->length = 0x05;
//   pduAddress->pduSessionType = IPV4;
//   pduAddress->pduAddressInformation = 0x3c3c0001;
//     printf("log out pduAddress\n");
//
//   struct SNSSAI *snssai;
//   snssai = calloc(1,sizeof(struct SNSSAI));
//   snssai->snssaiIEI = 0x22;
//   snssai->lengthofSNNASI = 0x04;
//   snssai->sstValue = 0x01010203;
//
//    printf("log out snssai\n");
//
//   struct QoSFlowDescription *qosFlowDescription;
//   qosFlowDescription = calloc(1,sizeof(struct QoSFlowDescription));
//   qosFlowDescription->qosFlowDescriptionIEI = 0x79;
//   qosFlowDescription->length = 0x0006;
//     printf("log out qosFlowDescription\n");
//
//   struct QoSFlowDescriptionUnit *qosFlowDescriptionUnit;
//   qosFlowDescriptionUnit = calloc(1,sizeof(struct QoSFlowDescriptionUnit));
//   qosFlowDescriptionUnit->qfi = QFI9;
//   qosFlowDescriptionUnit->operationcode = CREATE_NEW_QoS_FLOW_DESCRIPTION;
//   qosFlowDescriptionUnit->evalue = INCLUDED_OR_NOT_INCLUDED_IN_CREATE_AND_DELETE_OR_REPLACEMENT_IN_MODIFY;
//   qosFlowDescriptionUnit->parameterNumber = 0x01;
//    printf("log out qosFlowDescriptionUnit\n");
//
//   struct ParameterList *parameterList;
//   parameterList = calloc(1,sizeof(struct ParameterList));
//   parameterList->parameterIdentifier = 0x01;
//   parameterList->length = 0x01;
//   parameterList->parameterContent = calloc(parameterList->length,sizeof(uint8_t));
//   *(parameterList->parameterContent) = 0x09;
//    printf("log out parameterList\n");
//
//   qosFlowDescriptionUnit->parameterList = parameterList;
//   qosFlowDescription->qosFlowDescriptionUnit = qosFlowDescriptionUnit;
//
//   struct ExtendedProtocolConfigurationOptions *protocolConfigurationOptions;
//   protocolConfigurationOptions = calloc(1,sizeof(struct ExtendedProtocolConfigurationOptions));
//   protocolConfigurationOptions->IEI = 0x7b;
//   protocolConfigurationOptions->length = 0x0008;
//   protocolConfigurationOptions->configurationProtocol = FOR_USE_WITH_IP;
//   protocolConfigurationOptions->protocolID = 0x000d;
//   protocolConfigurationOptions->idLength = 0x04;
//   protocolConfigurationOptions->idContent = 0x08080808;
//
//   printf("log out protocolConfigurationOptions\n");
//
//   struct DNN *dnn;
//   dnn = calloc(1,sizeof(struct DNN));
//   dnn->DNNIEI = 0x25;
//   dnn->DNNLength = 0x09;
//   dnn->DNNValue = 0x08696e7465726e65;
//   dnn->DNNValueLast = 0x74;
//     printf("log out dnn\n");
//
//   containerPDUSessionEstablishmentAccept->pduSessionType = pduSessionType;
//   containerPDUSessionEstablishmentAccept->authorizedQoSRules = authorizedQoSRules;
//   containerPDUSessionEstablishmentAccept->sessionAMBR = sessionAMBR;
//   containerPDUSessionEstablishmentAccept->fivegsmcause = fivegsmcause;
//   containerPDUSessionEstablishmentAccept->pduAddress = pduAddress;
//   containerPDUSessionEstablishmentAccept->snssai = snssai;
//   containerPDUSessionEstablishmentAccept->qosFlowDescription = qosFlowDescription;
//   containerPDUSessionEstablishmentAccept->protocolConfigurationOptions = protocolConfigurationOptions;
//   containerPDUSessionEstablishmentAccept->dnn = dnn;
//
//   payloadContainer->containerPDUSessionEstablishmentAccept = containerPDUSessionEstablishmentAccept;
//    printf("log out payloadContainerEND\n");
//
//   struct PDUSessionIdentity *pduSessionIdentity;
//   pduSessionIdentity = calloc(1,sizeof(struct PDUSessionIdentity));
//   pduSessionIdentity->PDUSessionIEI = 0x12;
//   pduSessionIdentity->PDUSessionValue = 0x01;
//
//   messagePDUSessionEstablishmentAccept->payloadContainer = payloadContainer;
//   messagePDUSessionEstablishmentAccept->pduSessionIdentity = pduSessionIdentity;
//    printf("log out 2!\n");
//   secureMessage->plainNasMessage = messagePDUSessionEstablishmentAccept;
//   secureMessageEncode(encodeBuffer,secureMessage);
//   fprintf(stderr, "%lu\n", encodeBuffer->len);
//   for(int i=0;i<encodeBuffer->len;i++){
//       printf("%.2lx",(uint8_t)encodeBuffer->buffer[i]);
//   }
//
//   free(pduSessionIdentity);
//   free(dnn);
//   free(protocolConfigurationOptions);
//   free(parameterList);
//   free(qosFlowDescriptionUnit);
//   free(qosFlowDescription);
//   free(snssai);
//   free(pduAddress);
//   free(fivegsmcause);
//   free(sessionAMBR);
//   free(packetfilter);
//   free(qosRules);
//   free(authorizedQoSRules);
//   free(pduSessionType);
//   free(containerPDUSessionEstablishmentAccept);
//   free(payloadContainer);
//   free(messagePDUSessionEstablishmentAccept);
//   free(secureMessage);
//   free(encodeBuffer);
//   */
//   return 0;
//}
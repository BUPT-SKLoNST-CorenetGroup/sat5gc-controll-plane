#include"nasDecode.h"

void messageRegistrationRequestDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramRegistrationRequest == NULL){
        decodeBuffer->paramRegistrationRequest = calloc(1, sizeof(struct ParamRegistrationRequest));
    }

    decodeBuffer->paramRegistrationRequest->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != REGISTRATION_REQUEST){
        fprintf(stderr, "Incompatible message type for REGISTRATION_REQUEST - %.2lx", messageType);
        return;
    }
    (encodeBuffer->loc)++;
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramRegistrationRequest->messageType = messageType;

    decodeBuffer->paramRegistrationRequest->ngKSI = (uint8_t)((*(encodeBuffer->loc) & 0xF0) >> 4);
    decodeBuffer->paramRegistrationRequest->fiveGSRegistrationType = (uint8_t)(*(encodeBuffer->loc) & 0x0F);
    (encodeBuffer->loc)++;

    while(encodeBuffer->loc - start < encodeBuffer->len){
        ieDecode(&(encodeBuffer->loc), decodeBuffer);
    }
}

void messageAuthenticationResponseDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramAuthenticationResponse == NULL){
        decodeBuffer->paramAuthenticationResponse = calloc(1, sizeof(struct ParamAuthenticationResponse));
    }

    decodeBuffer->paramAuthenticationResponse->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != AUTHENTICATION_RESPONSE){
        fprintf(stderr, "Incompatible message type for AUTHENTICATION_RESPONSE - %.2lx\n", messageType);
        return;
    }
    (encodeBuffer->loc)++;
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramAuthenticationResponse->messageType = messageType;


    uint8_t ieId = *(encodeBuffer->loc);
    if(ieId != (uint8_t)0x2D){
        fprintf(stderr, "No ieId for AuthenticationResponseParameter\n");
        return;
    }
    else{
        (encodeBuffer->loc)++;
    }

    // don't care
    uint8_t paramLen = *(encodeBuffer->loc);

    memcpy(&(decodeBuffer->paramAuthenticationResponse->RES1), encodeBuffer->loc, sizeof(uint64_t));
    (encodeBuffer->loc)+=8;

    memcpy(&(decodeBuffer->paramAuthenticationResponse->RES2), encodeBuffer->loc, sizeof(uint64_t));
    (encodeBuffer->loc)+=8;

}

void messageSecurityModeCompleteEncode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramSecureModeComplete== NULL){
        decodeBuffer->paramSecureModeComplete = calloc(1, sizeof(struct ParamSecureModeComplete));
    }

    decodeBuffer->paramSecureModeComplete->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != SECURITY_MODE_COMPLETE){
        fprintf(stderr, "Incompatible message type for SECURITY_MODE_COMPLETE - %.2lx\n", messageType);
        return;
    }
    (encodeBuffer->loc)++;
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramSecureModeComplete->messageType = messageType;

    uint8_t ieId = *(encodeBuffer->loc);
    if(ieId != (uint8_t)0x77){
        fprintf(stderr, "unexpected ieId for 5GS mobile Identiy of SECURITY_MODE_COMPLETE - %.2lx\n", ieId);
        return;
    }
    else{
        (encodeBuffer->loc)++;
    }

    uint16_t len = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    len = len << 8 + *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t idType = ((uint8_t)0x0F & *(encodeBuffer->loc));

    decodeBuffer->paramSecureModeComplete->imeiSV = (uint64_t)(((uint8_t)0xF0 & *(encodeBuffer->loc))>>4);
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 + (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    // InsideContainer
    if(*(encodeBuffer->loc) != (uint8_t)0x71){
        fprintf(stderr, "unexpected ieId for Nas Message Container of SECURITY_MODE_COMPLETE - %.2lx\n", ieId);
        return;
    }
    else{
        (encodeBuffer->loc)++;
    }

    uint16_t containerLen = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    containerLen = (uint16_t)containerLen << 8 + *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    messageRegistrationRequestDecode(encodeBuffer, decodeBuffer);
}


void messageRegistrationCompleteDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){

    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramRegistrationComplete== NULL){
        decodeBuffer->paramRegistrationComplete = calloc(1, sizeof(struct ParamRegistrationComplete));
    }

    decodeBuffer->paramRegistrationComplete->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != REGISTRATION_COMPLETE){
        fprintf(stderr, "Incompatible message type for REGISTRATION_COMPLETE - %.2lx\n", messageType);
        return;
    }
}


void messageULNasTransportDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){

    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramULNasTransport== NULL){
        decodeBuffer->paramULNasTransport = calloc(1, sizeof(struct ParamULNasTransport));
    }

    decodeBuffer->paramULNasTransport->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != REGISTRATION_COMPLETE){
        fprintf(stderr, "Incompatible message type for REGISTRATION_COMPLETE - %.2lx\n", messageType);
        return;
    }
    else{
        (encodeBuffer->loc)++;
    }
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramULNasTransport->messageType = messageType;

    decodeBuffer->paramULNasTransport->containerType = *(encodeBuffer->loc);
    if(decodeBuffer->paramULNasTransport->containerType){

    }

    messagePDUSessionEstablishmentDecode(encodeBuffer, decodeBuffer);

    while(encodeBuffer->loc - start < encodeBuffer->len){
        ieDecode(&(encodeBuffer->loc), decodeBuffer);
    }
}


void messagePDUSessionEstablishmentDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    

}


void ieDecode(char** stream, struct DecodeStruct *decodeBuffer){
    uint8_t ieType = **stream;

    switch(ieType){
        case (uint8_t)0x77:
            ieFiveGSMobileIdentityDecode(stream, decodeBuffer);break;
        
        case (uint8_t)0x10:
            ieFiveGMMCapabilityDecode(stream, decodeBuffer);break;
        
        case (uint8_t)0x2E:
            ieUESecurityCapabilityDecode(stream, decodeBuffer);break;

        case (uint8_t)0x2F:
            ieNSSAIDecode(stream, decodeBuffer);break;
        
        case (uint8_t)0x53:
            ieFiveGSUpdateTypeDecode(stream, decodeBuffer);break;

        case (uint8_t)0x28:
            break;
        
        case (uint8_t)0x55:
            break;

        case (uint8_t)0x7B:
            break;
        
        // Half octet ieId
        default:{
            uint8_t halfOctetIeId = ieType & (uint8_t)0xF0;

            switch(halfOctetIeId){
                case 0x90:
                    break;

                case 0xA0:
                    break;
            }
        }
    }
}

// 0x77
void ieFiveGSMobileIdentityDecode(char** stream, struct DecodeStruct *decodeBuffer){

    if(**stream != (uint8_t)0x77){
        fprintf(stderr, "No ieId for FiveGSMobileIdentity");
    }
    else{
        (*stream)++;
    }

    uint16_t len = **stream;
    (*stream)++;

    len += len << 8 + **stream;
    (*stream)++;

    uint8_t typeIdentity = (**stream) & 0x0F;
    
    switch(typeIdentity){
        case SUCI:{

        }
        case FIVEG_GUTI:{

        }
        default: fprintf(stderr, "FiveGSMobileIdentity - typeIdentity error: %.2lx\n", typeIdentity);
    }
}

// 0x10
void ieFiveGMMCapabilityDecode(char** stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x10){
        fprintf(stderr, "No ieId for FiveGSMobileIdentity\n");
    }
    else{
        (*stream)++;
    }
    
    decodeBuffer->paramRegistrationRequest->mmCapabilityNum = **stream;
    (*stream)++;

    if(decodeBuffer->paramRegistrationRequest->mmCapabilityNum == (uint8_t)1){
        decodeBuffer->paramRegistrationRequest->mmCapabilitySet1 = **stream;
        (*stream)++;
    }
    else if(decodeBuffer->paramRegistrationRequest->mmCapabilityNum == (uint8_t)2){
        decodeBuffer->paramRegistrationRequest->mmCapabilitySet1 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->mmCapabilitySet2 = **stream;
        (*stream)++;
    }
    else{
        decodeBuffer->paramRegistrationRequest->mmCapabilitySet1 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->mmCapabilitySet2 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->mmCapabilitySet3 = **stream;
        (*stream)++;
    }

}

// 0x2E
void ieUESecurityCapabilityDecode(char** stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x2E){
        fprintf(stderr, "No ieId for UESecurityCapability\n");
    }
    else{
        (*stream)++;
    }

    decodeBuffer->paramRegistrationRequest->ueSecurityCapabilityNum = **stream;
    (*stream)++;

    if(decodeBuffer->paramRegistrationRequest->mmCapabilityNum == (uint8_t)2){
        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet1 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet2 = **stream;
        (*stream)++;
    }
    else if(decodeBuffer->paramRegistrationRequest->mmCapabilityNum == (uint8_t)4){
        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet1 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet2 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet3 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet4 = **stream;
        (*stream)++;
    }
}

// 0x2F
void ieNSSAIDecode(char** stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x2F){
        fprintf(stderr, "No ieId for NSSAI\n");
    }
    else{
        (*stream)++;
    }

    uint8_t len = **stream;
    (*stream)++;

    if(len == (uint8_t)1){
        decodeBuffer->paramRegistrationRequest->SST = **stream;
        (*stream)++;

        uint32_t sd = **stream;
        (*stream)++;

        sd = sd << 8 + **stream;
        (*stream)++;

        sd = sd << 8 + **stream;
        (*stream)++;

        sd = sd << 8 + **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->SD = sd;
    }
    else{
        fprintf(stderr, "multiple NSSAI, TODO\n");
        while(len--){
            (*stream)+=5;
        }
    }
}

// 0x53
void ieFiveGSUpdateTypeDecode(char** stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x53){
        fprintf(stderr, "No ieId for FiveGSUpdateType\n");
    }
    else{
        (*stream)++;
    }

    // 不关心length
    (*stream)++;

    decodeBuffer->paramRegistrationRequest->typeSet = **stream;
    (*stream)++;
}


bool IA_5g128aes_Check(char* data, uint32_t length){
    return true;
}
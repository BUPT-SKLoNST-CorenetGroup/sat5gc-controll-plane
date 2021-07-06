#include"nasDecode.h"

void messageRegistrationRequestDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramRegistrationRequest == NULL){
        decodeBuffer->paramRegistrationRequest = calloc(1, sizeof(struct ParamRegistrationRequest));
    }

    decodeBuffer->paramRegistrationRequest->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t len = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != REGISTRATION_REQUEST){
        fprintf(stderr, "Incompatible message type for REGISTRATION_REQUEST - %.2lx", messageType);
        return;
    }
    (encodeBuffer->loc)++;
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

    uint8_t len = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != AUTHENTICATION_RESPONSE){
        fprintf(stderr, "Incompatible message type for AUTHENTICATION_RESPONSE - %.2lx\n", messageType);
        return;
    }
    (encodeBuffer->loc)++;
    decodeBuffer->paramAuthenticationResponse->messageType = messageType;


    uint8_t ieId = *(encodeBuffer->loc);
    if(ieId != (uint8_t)0x2D){
        fprintf(stderr, "No ieId for AuthenticationResponseParameter\n");
    }
    (encodeBuffer->loc)++;

    // don't care
    uint8_t paramLen = *(encodeBuffer->loc);

    memcpy(&(decodeBuffer->paramAuthenticationResponse->RES1), encodeBuffer->loc, sizeof(uint64_t));
    (encodeBuffer->loc)+=8;

    memcpy(&(decodeBuffer->paramAuthenticationResponse->RES2), encodeBuffer->loc, sizeof(uint64_t));
    (encodeBuffer->loc)+=8;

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
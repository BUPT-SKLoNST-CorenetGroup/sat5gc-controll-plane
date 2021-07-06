#include"nasDecode.h"

void messageRegistrationRequestDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramAuthenticationResponse == NULL){
        decodeBuffer->paramAuthenticationResponse = calloc(1, sizeof(struct ParamRegistrationRequest));
    }

    decodeBuffer->paramRegistrationRequest->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t len = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != REGISTRATION_REQUEST){
        perror("Incompatible message type for REGISTRATION_REQUEST!");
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


void ieDecode(char** stream, struct DecodeStruct *decodeBuffer){
    uint8_t ieType = **stream;

    switch(ieType){
        case 
    }
}


bool IA_5g128aes_Check(char* data, uint32_t length){
    return true;
}
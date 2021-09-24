#include"nasMessage.h"
#include<string.h>
#include<stdlib.h>

// Features
// TODO
bool IA_5g128aes_Check(char* data, uint32_t length);

// nasMessageDecode
// TODO
void nasMessageDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodebuffer);

// PlainMessageEncode
void messageRegistrationRequestDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messageAuthenticationResponseDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messageSecurityModeCompleteEncode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messageRegistrationCompleteDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messageULNasTransportDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messagePDUSessionEstablishmentDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);

// IE Decode, a lot TODO
void ieDecode(char** stream, struct DecodeStruct *decodeBuffer);
// TODO
void ieFiveGSMobileIdentityDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieFiveGMMCapabilityDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieUESecurityCapabilityDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieNSSAIDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieFiveGSUpdateTypeDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieFiveGSMCapabilityDecode(char **stream, struct DecodeStruct *decodeBuffer);

void ieFiveGSMCapabilityDecode(char **stream, struct DecodeStruct *decodeBuffer);
void iePDUSessionIdentity2Decode(char **stream, struct DecodeStruct *decodeBuffer);
void ieExtendedProtocolConfigurationOptionDecode(char **stream, struct DecodeStruct *decodeBuffer);
void ieDNNDecode(char **stream, struct DecodeStruct *decodeBuffer);
void ieDNNDecode(char **stream, struct DecodeStruct *decodeBuffer);
void iePDUSessionTypeDecode(char **stream, struct DecodeStruct *decodeBuffer);
void ieSSCModeDecode(char **stream, struct DecodeStruct *decodeBuffer);
void ieRequestTypeDecode(char **stream, struct DecodeStruct *decodeBuffer);
 
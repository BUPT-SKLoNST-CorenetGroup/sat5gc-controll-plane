#include"nasMessage.h"
#include<string.h>
#include<stdlib.h>

// Features
uint32_t IA_5g128aes_Calculate(char* data, uint32_t length);


// PlainMessageEncode
void messageRegistrationRequesetEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationRequest *messageRegistrationRequeset);
void messageAuthenticationRequestEncode(struct EncodeBuffer *encodeBuffer, struct MessageAuthenticationRequest *messageAuthenticationRequest);
void messageSecurityCommandEncode(struct EncodeBuffer *encodeBuffer, struct MessageSecurityModeCommand *messageSecurityModeCommand);
void messageRegistrationAcceptEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationAccept *messageRegistrationAccept);

// SecurityMessageEncode
void secureMessageEncode(struct EncodeBuffer *encodeBuffer, struct SecureNasMessage *secureNasMessage);

// IE Encode
void ieFiveGSMobileIdentityEncode(char** stream, struct FiveGSMobileIdentity *fivegsMobileId);
void ieFiveGMMCapabilityEncode(char** stream, struct FiveGMMCapability *fiveGMMCapability);
void ieUESecurityCapabilityEncode(char** stream, struct UESecurityCapability *ueSecurityCapability);
void ieNSSAIEncode(char** stream, struct NSSAI *requestedNSSAI);
void ieFiveGSUpdateTypeEncode(char** stream, struct FiveGSUpdateType *fiveGSUpdateType);

void ieABBAEncode(char** stream, struct ABBA *abba);
void ieAuthenticationParameterRANDEncode(char** stream, struct AuthenticationParameterRAND *authenticationParameterRAND);
void ieAuthenticationParameterAUTNEncode(char** stream, struct AuthenticationParameterAUTN *authenticationParameterAUTN);
void ieEAPMessageEncode(char** stream, struct EAPMessage *eapMessage);
void ieNasSecurityAlgorithmsEncode(char **stream, struct NasSecurityAlgorithms *nasSecurityAlgorithms);
void ieIMEISVEncode(char **stream, struct IMEISVRequest *imeiSV);
void ieAdditional5gSecurityInformationEncode(char **stream, struct Additional5gSecurityInformation *additional5gSecurityInformation);


void ieFiveGSRegistrationResultEncode(char **stream, struct FiveGSRegistrationResult *fiveGSRegistrationResult);
void ieFiveGSTrackingAreaIdentityListEncode(char **stream, struct FiveGSTrackingAreaIdentityList *fiveGSTrackingAreaIdentityList);
void ieGPRSTimer2Encode(char **stream, struct GPRSTimer2 *gprsTimer);
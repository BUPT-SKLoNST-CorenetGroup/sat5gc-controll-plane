#include"nasMessage.h"
#include<string.h>
#include<stdlib.h>


// MessageEncode
void messageRegistrationRequesetEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationRequest *messageRegistrationRequeset);
void messageAuthenticationRequestEncode(struct EncodeBuffer *encodeBuffer, struct MessageAuthenticationRequest *messageAuthenticationRequest);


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


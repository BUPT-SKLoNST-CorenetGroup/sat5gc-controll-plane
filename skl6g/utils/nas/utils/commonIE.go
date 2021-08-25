package utils

// TS 24 501 9.11.3.7.1
const (
	FiveGSRegistrationInitialRegistration          uint8 = 0x01
	FiveGSRegistrationMobilityRegistrationUpdating uint8 = 0x02
	FiveGSRegistrationPeriodicRegistrationUpdating uint8 = 0x03
	FiveGSRegistrationEmergencyRegistration        uint8 = 0x04
	FiveGSRegistrationReserved                     uint8 = 0x05
)

//TS 24 501 9.11.3.4.1
const (
	FiveGSMobileIdentityNoIdentity uint8 = 0x00
	FiveGSMobileIdentitySUCI       uint8 = 0x01
	FiveGSMobileIdentity5GGUTI     uint8 = 0x02
	FiveGSMobileIdentityIMEI       uint8 = 0x03
	FiveGSMobileIdentity5GSTMSI    uint8 = 0x04
	FiveGSMobileIdentityIMEISV     uint8 = 0x05
	FiveGSMobileIdentityMACADDRESS uint8 = 0x06
)

//TS 24 501 9.11.3.4.1
const (
	SupiFormatIMSI                      uint8 = 0x00
	SupiFormatNetworkSpecificIdentifier uint8 = 0x01
	SupiFormatGCI                       uint8 = 0x02
	SupiFormatGLI                       uint8 = 0x03
)

const (
	ProtectionSchemeIdentifierNullScheme          int = 0
	ProtectionSchemeIdentifierECIESSchemeProfileA int = 1
	ProtectionSchemeIdentifierECIESSchemeProfileB int = 2
)

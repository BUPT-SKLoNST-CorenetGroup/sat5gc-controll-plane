package utils

import "C"
import "errors"

const (
	MessageTypeRegistrationRequest                              uint8 = 65
	MessageTypeRegistrationAccept                               uint8 = 66
	MessageTypeRegistrationComplete                             uint8 = 67
	MessageTypeRegistrationReject                               uint8 = 68
	MessageTypeDeregistrationRequestUEOriginatingDeregistration uint8 = 69
	MessageTypeDeregistrationAcceptUEOriginatingDeregistration  uint8 = 70
	MessageTypeDeregistrationRequestUETerminatedDeregistration  uint8 = 71
	MessageTypeDeregistrationAcceptUETerminatedDeregistration   uint8 = 72
	MessageTypeServiceRequest                                   uint8 = 76
	MessageTypeServiceReject                                    uint8 = 77
	MessageTypeServiceAccept                                    uint8 = 78
	MessageTypeConfigurationUpdateCommand                       uint8 = 84
	MessageTypeConfigurationUpdateComplete                      uint8 = 85
	MessageTypeAuthenticationRequest                            uint8 = 86
	MessageTypeAuthenticationResponse                           uint8 = 87
	MessageTypeAuthenticationReject                             uint8 = 88
	MessageTypeAuthenticationFailure                            uint8 = 89
	MessageTypeAuthenticationResult                             uint8 = 90
	MessageTypeIdentityRequest                                  uint8 = 91
	MessageTypeIdentityResponse                                 uint8 = 92
	MessageTypeSecurityModeCommand                              uint8 = 93
	MessageTypeSecurityModeComplete                             uint8 = 94
	MessageTypeSecurityModeReject                               uint8 = 95
	MessageTypeStatus5GMM                                       uint8 = 100
	MessageTypeNotification                                     uint8 = 101
	MessageTypeNotificationResponse                             uint8 = 102
	MessageTypeULNASTransport                                   uint8 = 103
	MessageTypeDLNASTransport                                   uint8 = 104

	MessageTypePDUSessionEstablishmentRequest      uint8 = 193
	MessageTypePDUSessionEstablishmentAccept       uint8 = 194
	MessageTypePDUSessionEstablishmentReject       uint8 = 195
	MessageTypePDUSessionAuthenticationCommand     uint8 = 197
	MessageTypePDUSessionAuthenticationComplete    uint8 = 198
	MessageTypePDUSessionAuthenticationResult      uint8 = 199
	MessageTypePDUSessionModificationRequest       uint8 = 201
	MessageTypePDUSessionModificationReject        uint8 = 202
	MessageTypePDUSessionModificationCommand       uint8 = 203
	MessageTypePDUSessionModificationComplete      uint8 = 204
	MessageTypePDUSessionModificationCommandReject uint8 = 205
	MessageTypePDUSessionReleaseRequest            uint8 = 209
	MessageTypePDUSessionReleaseReject             uint8 = 210
	MessageTypePDUSessionReleaseCommand            uint8 = 211
	MessageTypePDUSessionReleaseComplete           uint8 = 212
	MessageTypeStatus5GSM                          uint8 = 214
)

func GetMessageType(plainMsg C.struct_DecodeStruct) (uint8, error) {
	if plainMsg.messageType == nil {
		return 0, errors.New("plain message uncompleted")
	}
	return uint8(plainMsg.messageType), nil
}

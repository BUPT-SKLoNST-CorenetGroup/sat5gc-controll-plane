package handler

import (
	"source/skl6g/nf_services/smf/models"
	"strconv"
)

// IsSmfProcessPduSessionEstablishRequest - 判断SMF能否处理pdu session建立的请求
func IsSmfProcessPduSessionEstablishRequest() bool { return true }

// CreateSMContext - SMF creates an SM context and responds to the AMF by providing an SM Context ID
func CreateSMContext(SmContextCreateData models.SmContextCreateData) (smContext models.SmContextCreatedData, err error) {
	smContext = models.SmContextCreatedData{
		SmContextId:  SmContextCreateData.Supi + "-" + strconv.FormatInt(int64(SmContextCreateData.PduSessionId), 10),
		PduSessionId: SmContextCreateData.PduSessionId,
		SNssai:       SmContextCreateData.SNssai,
	}
	return smContext, nil
}

// DecideWhetherAcceptPduSessionRequest - SMF decides whether to accept or reject the PDU Session request
func DecideWhetherAcceptPduSessionRequest(rate models.MaxIntegrityProtectedDataRate) bool {
	return true
}

//SMF shall identify the existing PDU session or emergency PDU session based on the PDU Session ID
func IdentifyExisitedPduSessionOrEmergencyPduSession(SmContextCreateData models.SmContextCreateData) {
}

//SMF updates SM context
func UpdateSMContext(SmContextCreateData models.SmContextCreateData) {}

//TODO - N1N2 message deal
func N1N2MsgTransferProcess(result []byte) bool {
	return true
}

//SMF may use DNN Selection Mode when deciding whether to accept or reject the UE request
//TODO fill into a string
func useDNNSelectionMode() {}

//distinguish Establishment cause is associated with priority services
func establishmentCauseAssociatedWithPriorityServicesOrNot() bool { return true }

//SMF uses the Message Priority header to determine if the UE request is subject to exemption from NAS level congestion control
func ueRequestForNASCC(msgPriorityHeader string) bool { return true }

//if the SMF (in the VPLMN) is not able to process some part of the N1 SM information that Home Routed Roaming is required
func processN1SMInfo() bool { return true }

//UP Security Policy for the PDU Session is determined to have Integrity Protection set to "Required"
func uPsecPolicyForPDUSession() bool { return true }

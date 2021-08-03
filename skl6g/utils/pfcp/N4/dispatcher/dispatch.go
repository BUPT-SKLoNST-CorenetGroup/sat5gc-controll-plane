package dispatcher

import (
	"../../../../../../vendor/github.com/wmnsk/go-pfcp/message"
	"../handler"
	"log"
)

//var tar string = "Association Setup Request"

func Dispatch(msg message.Message) []byte {
	switch msg.MessageTypeName() {
	case "Heartbeat Request":
		return handler.HandlePfcpHeartbeatRequest(msg)
	case "Heartbeat Response":
		return handler.HandlePfcpHeartbeatResponse(msg)
	case "PFD Management Request":
		return handler.HandlePfcpPfdManagementRequest(msg)
	case "PFD Management Response":
		return handler.HandlePfcpPfdManagementResponse(msg)
	case "Association Setup Request":
		return handler.HandlePfcpAssociationSetupRequest(msg)
	case "Association Setup Response":
		return handler.HandlePfcpAssociationSetupResponse(msg)
	case "Association Update Request":
		return handler.HandlePfcpAssociationUpdateRequest(msg)
	case "Association Update Response":
		return handler.HandlePfcpAssociationUpdateResponse(msg)
	case "Association Release Request":
		return handler.HandlePfcpAssociationReleaseRequest(msg)
	case "Association Release Response":
		return handler.HandlePfcpAssociationReleaseResponse(msg)
	case "Version Not Supported Response":
		return handler.HandlePfcpVersionNotSupportedResponse(msg)
	case "Node Report Request":
		return handler.HandlePfcpNodeReportRequest(msg)
	case "Node Report Response":
		return handler.HandlePfcpNodeReportResponse(msg)
	case "Session Set Deletion Request":
		return handler.HandlePfcpSessionSetDeletionRequest(msg)
	case "Session Set Deletion Response":
		return handler.HandlePfcpSessionSetDeletionResponse(msg)
	case "Session Establishment Request":
		return handler.HandlePfcpSessionEstablishmentRequest(msg)
	case "Session Establishment Response":
		return handler.HandlePfcpSessionEstablishmentResponse(msg)
	case "Session Modification Request":
		return handler.HandlePfcpSessionModificationRequest(msg)
	case "Session Modification Response":
		return handler.HandlePfcpSessionModificationResponse(msg)
	case "Session Deletion Request":
		return handler.HandlePfcpSessionDeletionResquest(msg)
	case "Session Deletion Response":
		return handler.HandlePfcpSessionDeletionResponse(msg)
	case "Session Report Request":
		return handler.HandlePfcpSessionReportRequest(msg)
	case "Session Report Response":
		return handler.HandlePfcpSessionReportResponse(msg)
	default:
		log.Printf("Unknown PFCP message type: %s", msg.MessageTypeName())
		tmp := []byte{1}
		return tmp
	}
}

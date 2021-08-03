package handler

import (
	"../../../../../../vendor/github.com/wmnsk/go-pfcp/message"
	"../transport"
	"log"
)

func HandlePfcpHeartbeatRequest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpHeartbeatResponse()
}

func HandlePfcpHeartbeatResponse(msg message.Message) []byte {
	log.Printf("PFCP Heartbeat Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpPfdManagementRequest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpPfdManagementResponse()
}

func HandlePfcpPfdManagementResponse(msg message.Message) []byte {
	log.Printf("PFCP PFD Management Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

//Association set up
func HandlePfcpAssociationSetupRequest(msg message.Message) []byte {
	hbreq, ok := msg.(*message.AssociationSetupRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}

	ty := msg.MessageTypeName()
	log.Printf("type the message: %s", msg.MessageTypeName())

	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("got: %s with TS: %s", ty, ts)
	}

	return transport.SendPfcpAssociationSetupResponse()
}

func HandlePfcpAssociationSetupResponse(msg message.Message) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

func HandlePfcpAssociationUpdateRequest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpAssociationUpdateResponse()
}

func HandlePfcpAssociationUpdateResponse(msg message.Message) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpAssociationReleaseRequest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpAssociationReleaseResponse()
}

func HandlePfcpAssociationReleaseResponse(msg message.Message) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

//Session establishment
func HandlePfcpSessionEstablishmentRequest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpSessionEstablishmentResponse()
}

func HandlePfcpSessionEstablishmentResponse(msg message.Message) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionModificationRequest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpSessionModificationResponse()
}

func HandlePfcpSessionModificationResponse(msg message.Message) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionDeletionResquest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpSessionDeletionResponse()
}

func HandlePfcpSessionDeletionResponse(msg message.Message) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionSetDeletionRequest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpSessionSetDeletionResponse()
}

func HandlePfcpSessionSetDeletionResponse(msg message.Message) []byte {
	log.Printf("PFCP Session Set Deletion Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionReportRequest(msg message.Message) []byte {
	log.Printf("type the message: %s", msg.MessageTypeName())
	return transport.SendPfcpSessionReportResponse()
}

func HandlePfcpSessionReportResponse(msg message.Message) []byte {
	log.Printf("PFCP Session Report Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpVersionNotSupportedResponse(msg message.Message) []byte {
	log.Printf("PFCP Version Not Support Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpNodeReportRequest(msg message.Message) []byte {
	log.Printf("PFCP Node Report Request handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpNodeReportResponse(msg message.Message) []byte {
	log.Printf("PFCP Node Report Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

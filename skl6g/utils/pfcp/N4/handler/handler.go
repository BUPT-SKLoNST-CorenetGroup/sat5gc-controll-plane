package handler

import (
	"github.com/wmnsk/go-pfcp/message"
	"log"
	"net"
	"source/skl6g/utils/pfcp/N4/transport"
	"source/skl6g/utils/pfcp/context"
	"source/skl6g/utils/pfcp/gtp"
)

func HandlePfcpHeartbeatRequest(msg message.Message, addr *net.Addr){
	hbreq, ok := msg.(*message.HeartbeatRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}
	ty := msg.MessageTypeName()
	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("got: %s with TS: %s", ty, ts)
	}

	transport.SendPfcpHeartbeatResponse("127.0.0.1")
}

func HandlePfcpHeartbeatResponse(msg message.Message, addr *net.Addr){
	hbres, ok := msg.(*message.HeartbeatResponse) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}
	ty := msg.MessageTypeName()
	ts, err := hbres.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("got: %s with TS: %s", ty, ts)
	}
	upf := context.RetrieveUPFNodeByNodeID("127.0.0.2")
	upf.UPFStatus = context.HeartbeatSettingUp
}

//Association set up
func HandlePfcpAssociationSetupRequest(msg message.Message, addr *net.Addr){
	hbreq, ok := msg.(*message.AssociationSetupRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}

	ty := msg.MessageTypeName()
	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("got: %s with TS: %s", ty, ts)
	}

	nodeId, err := hbreq.NodeID.NodeID()
	//log.Printf("type the Node ID: %s with the same IP: %d", nodeId, &addr)

	transport.SendPfcpAssociationSetupResponse(nodeId)
}

func HandlePfcpAssociationSetupResponse(msg message.Message, addr *net.Addr) {
	hbreq, ok := msg.(*message.AssociationSetupResponse) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}
	ty := msg.MessageTypeName()
	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("got: %s with TS: %s", ty, ts)
	}

	nodeId, err := hbreq.NodeID.NodeID()
	if err != nil {
		log.Printf("type the err: %s",  err)
	}
	upf := context.RetrieveUPFNodeByNodeID(nodeId)
	upf.UPFStatus = context.AssociatedSetUpSuccess
}

//Session establishment
func HandlePfcpSessionEstablishmentRequest(msg message.Message, addr *net.Addr) {
	hbreq, ok := msg.(*message.SessionEstablishmentRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}

	ty := msg.MessageTypeName()
	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("got: %s with TS: %s", ty, ts)
	}

	//deal with the request message
	CpNodeId, err := hbreq.NodeID.NodeID()
	if err != nil {
		log.Printf("type the err: %s",  err)
	}

	SmfSeid := hbreq.SEID()
	//SmfSmContext := context.GetSMContextBySEID(SmfSeid)

	UpNodeIp := "172.0.0.2"
	var UpfSeid uint64 = 1
	sm_context := context.NewSMContext(UpfSeid)
	pfcpcontext := context.NewPfcpContext(UpNodeIp, sm_context.LocalSEID)

	pfcpcontext.NodeID = UpNodeIp
	pfcpcontext.LocalSEID = UpfSeid
	pfcpcontext.RemoteSEID = SmfSeid

	pfcpcontext.CPDRs.PDRID = 0x05
	pfcpcontext.CPDRs.PDI.LocalFTeid.Teid = 0x01
	pfcpcontext.CPDRs.PDI.LocalFTeid.Ipv4Address = "127.0.0.2"
	pfcpcontext.CPDRs.PDI.UEIPAddress = "127.0.0.2"

	transport.SendPfcpSessionEstablishmentResponse(CpNodeId, pfcpcontext)
}

func HandlePfcpSessionEstablishmentResponse(msg message.Message, addr *net.Addr) {
	hbres, ok := msg.(*message.SessionEstablishmentResponse) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}
	ty := msg.MessageTypeName()
	log.Printf("got: %s", ty)

	nodeId, err := hbres.NodeID.NodeID()
	if err != nil {
		log.Printf("type the err: %s",  err)
	}

	upf := context.RetrieveUPFNodeByNodeID(nodeId)
	upf.UPFStatus = context.SessionEstablishSuccess
}

func HandlePfcpSessionModificationRequest(msg message.Message, addr *net.Addr) {
	hbreq, ok := msg.(*message.SessionModificationRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}

	ty := msg.MessageTypeName()
	log.Printf("got: %s", ty)

	nodeId, err := hbreq.NodeID.NodeID()
	if err != nil {
		log.Printf("type the err: %s",  err)
	}

	SmfSeid := hbreq.SEID()
	//SmfSmContext := context.GetSMContextBySEID(SmfSeid)
	Smfpfcpcontext := context.FindPfcpcontextByNodeID(nodeId, SmfSeid)

	UpNodeIp := "172.0.0.2"
	var UpfSeid uint64 = 1
	sm_context := context.NewSMContext(UpfSeid)
	pfcpcontext := context.NewPfcpContext(UpNodeIp, sm_context.LocalSEID)

	gtp.GTP_U(Smfpfcpcontext, pfcpcontext)

	transport.SendPfcpSessionModificationResponse(nodeId, pfcpcontext)
}

func HandlePfcpSessionModificationResponse(msg message.Message, addr *net.Addr) {
	ty := msg.MessageTypeName()
	log.Printf("got: %s", ty)

	nodeId := "127.0.0.2"
	upf := context.RetrieveUPFNodeByNodeID(nodeId)
	upf.UPFStatus = context.SessionModifiedSuccess
}



//----------------------
func HandlePfcpPfdManagementRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpPfdManagementResponse("127.0.0.1")
}

func HandlePfcpPfdManagementResponse(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP PFD Management Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpAssociationUpdateRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpAssociationUpdateResponse("127.0.0.1")
}

func HandlePfcpAssociationUpdateResponse(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP Association Update Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpAssociationReleaseRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpAssociationReleaseResponse("127.0.0.1")
}

func HandlePfcpAssociationReleaseResponse(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionDeletionResquest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpSessionDeletionResponse("127.0.0.1")
}

func HandlePfcpSessionDeletionResponse(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionSetDeletionRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpSessionSetDeletionResponse("127.0.0.1")
}

func HandlePfcpSessionSetDeletionResponse(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP Session Set Deletion Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionReportRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpSessionReportResponse("127.0.0.1")
}

func HandlePfcpSessionReportResponse(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP Session Report Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpVersionNotSupportedResponse(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP Version Not Support Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpNodeReportRequest(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP Node Report Request handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpNodeReportResponse(msg message.Message, addr *net.Addr) []byte{
	log.Printf("PFCP Node Report Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

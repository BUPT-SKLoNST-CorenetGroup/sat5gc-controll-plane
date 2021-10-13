package handler

import (
	"log"
	"source/skl6g/utils/pfcp/context"
	"source/skl6g/utils/pfcp/N4/transport"
	"source/skl6g/utils/pfcp/N4/udp"
	"source/skl6g/utils/pfcp/context"
	"time"
)


func createPfcpSessionContext() {
	cpNodeId := "127.0.0.1"
	upNodeId := "127.0.0.2"
	var CpSeid uint64 = 0
	sm_context := context.NewSMContext(CpSeid)
	pfcpcontext := context.NewPfcpContext(cpNodeId, sm_context.LocalSEID)
	log.Printf("pfcpcontext.NodeId = %s", pfcpcontext.NodeID)
	transport.SendPfcpSessionEstablishmentRequest(upNodeId, pfcpcontext)
}

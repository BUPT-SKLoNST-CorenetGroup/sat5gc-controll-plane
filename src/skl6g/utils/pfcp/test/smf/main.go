package main

import (
	"../../N4/transport"
	"../../N4/udp"
)

func main() {
	//addr, err := net.ResolveUDPAddr("udp", "127.0.0.2:8805")
	//if err != nil {
	//	log.Printf("Wrong Ipaddress")
	//}
	//log.Printf("test for the waiting")
	transport.SendPfcpAssociationSetupRequest(udp.SendPFCP)
	transport.SendPfcpAssociationReleaseRequest(udp.SendPFCP)
	transport.SendPfcpAssociationUpdateRequest(udp.SendPFCP)

	transport.SendPfcpSessionDeletionRequest(udp.SendPFCP)
	transport.SendPfcpSessionEstablishmentRequest(udp.SendPFCP)
	transport.SendPfcpSessionSetDeletionRequest(udp.SendPFCP)
	transport.SendPfcpSessionModificationRequest(udp.SendPFCP)
	transport.SendPfcpSessionReportRequest(udp.SendPFCP)

	transport.SendPfcpHeartbeatRequest(udp.SendPFCP)
	transport.SendPfcpPfdManagementRequest(udp.SendPFCP)
}

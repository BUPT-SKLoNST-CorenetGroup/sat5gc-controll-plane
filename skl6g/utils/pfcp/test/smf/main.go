package main

import (
	"log"
	"source/skl6g/utils/pfcp/N4/dispatcher"
	"source/skl6g/utils/pfcp/N4/transport"
	"source/skl6g/utils/pfcp/N4/udp"
	"source/skl6g/utils/pfcp/context"
	"time"
)

func main() {
	//addr, err := net.ResolveUDPAddr("udp", "127.0.0.2:8805")
	//if err != nil {
	//	log.Printf("Wrong Ipaddress")
	//}

	log.Printf("Another thread beginning")
	udp.Run(dispatcher.Dispatch, "127.0.0.1:8805")
	nodeId := "127.0.0.2"
	upf := context.NewUPF(nodeId)
	transport.SendPfcpAssociationSetupRequest(nodeId)
	time.Sleep(time.Second * 5)
	if upf.UPFStatus == context.AssociatedSetUpSuccess {
		go func() {
			ticker := time.NewTicker(time.Second * 5)
			
			for {
				<-ticker.C
				transport.SendPfcpHeartbeatRequest(nodeId)
				time.Sleep(time.Second * 1)
				if upf.UPFStatus == context.HeartbeatSettingUp {
					log.Printf("heartbeat successful!" )
				}
			}
		}()
	}
	time.Sleep(time.Second * 10)
	if upf.UPFStatus == context.HeartbeatSettingUp {
		cpNodeId := "127.0.0.1"
		upNodeId := "127.0.0.2"
		var CpSeid uint64 = 0
		sm_context := context.NewSMContext(CpSeid)
		pfcpcontext := context.NewPfcpContext(cpNodeId, sm_context.LocalSEID)
		log.Printf("pfcpcontext.NodeId = %s", pfcpcontext.NodeID)
		transport.SendPfcpSessionEstablishmentRequest(upNodeId, pfcpcontext)
		//transport.SendPfcpSessionEstablishmentRequest(nodeId)
		time.Sleep(time.Second * 3)
		if upf.UPFStatus == context.SessionEstablishSuccess {
			pfcpcontext.CPDRs.PDI.UEIPAddress = "60.60.0.1"
			transport.SendPfcpSessionModificationRequest(nodeId, pfcpcontext)
			//time.Sleep(time.Second * 3)
			//if upf.UPFStatus == context.SessionModifiedSuccess {
			//	log.Printf("SessionModified successful!" )
			//}
		}
	}

	for{
		time.Sleep(time.Second * 1)
	}
}

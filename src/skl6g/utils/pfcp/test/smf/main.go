package main

import (
	"log"
	"source/src/skl6g/utils/pfcp/N4/dispatcher"
	"source/src/skl6g/utils/pfcp/N4/transport"
	"source/src/skl6g/utils/pfcp/N4/udp"
	"source/src/skl6g/utils/pfcp/context"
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
	for i := 0; i <= 2; i++ {
		if upf.UPFStatus == context.AssociatedSetUpSuccess {
			transport.SendPfcpHeartbeatRequest(nodeId)
			time.Sleep(time.Second * 5)
			if upf.UPFStatus == context.HeartbeatSettingUp {
				log.Printf("heartbeat successful!" )
				upf.UPFStatus = context.AssociatedSetUpSuccess
			}
		}
		time.Sleep(time.Second * 5)
	}
	go func() {
		ticker := time.NewTicker(time.Second * 5)

		for {
			<-ticker.C
			transport.SendPfcpHeartbeatRequest(nodeId)
		}
	}()
	if upf.UPFStatus == context.AssociatedSetUpSuccess {
		transport.SendPfcpSessionEstablishmentRequest(nodeId)
		time.Sleep(time.Second * 5)
		if upf.UPFStatus == context.SessionEstablishSuccess {
			transport.SendPfcpSessionModificationRequest(nodeId)
			time.Sleep(time.Second * 5)
			if upf.UPFStatus == context.SessionModifiedSuccess {
				log.Printf("SessionModified successful!" )
			}
		}
	}

	time.Sleep(time.Second * 10)
	for {
	}
	//log.Printf("Another thread end")
}



//ListNode fast = head , slow = head;
//while(fast != null){
//fast = fast.next.next;
//slow = slow.next;
//}

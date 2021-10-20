package handler

import (
	"log"
	"source/skl6g/utils/pfcp/N4/dispatcher"
	"source/skl6g/utils/pfcp/N4/transport"
	"source/skl6g/utils/pfcp/N4/udp"
	"source/skl6g/utils/pfcp/context"
	"strconv"
	"time"
)


//createPfcpSessionContext - 把upf需要的信息传给pfcp
func createPfcpSessionContext(ueIpNum int) {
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
		cpNodeId := "127.0.0.1" // smf ip
		upNodeId := "127.0.0.2" // upf ip
		//var CpSeid uint64 = 0
		var CpSeid uint64 = uint64(ueIpNum)
		sm_context := context.NewSMContext(CpSeid)
		pfcpcontext := context.NewPfcpContext(cpNodeId, sm_context.LocalSEID)
		log.Printf("pfcpcontext.NodeId = %s", pfcpcontext.NodeID)
		transport.SendPfcpSessionEstablishmentRequest(upNodeId, pfcpcontext)
		//transport.SendPfcpSessionEstablishmentRequest(nodeId)
		time.Sleep(time.Second * 3)
		if upf.UPFStatus == context.SessionEstablishSuccess {
			//pfcpcontext.CPDRs.PDI.UEIPAddress = "60.60.0.1"
			pfcpcontext.CPDRs.PDI.UEIPAddress = createUeIp(ueIpNum)
			transport.SendPfcpSessionModificationRequest(nodeId, pfcpcontext)
		}
	}

	for{
		time.Sleep(time.Second * 1)
	}
}

//createUeIp - 分配ip给ue
func createUeIp(ipNum int) string {
	//ueIpList := []string{strconv.Itoa(rand.Intn(100)), strconv.Itoa(rand.Intn(100)),
	//	strconv.Itoa(rand.Intn(100)), strconv.Itoa(rand.Intn(10)),}
	//ueIp := ueIpList[0] + "." + ueIpList[1] + "." + ueIpList[2] + "." + ueIpList[3]
	ueIpList := []int{60, 60, 0 + ipNum / 100, ipNum % 100}
	ueIp := strconv.Itoa(ueIpList[0]) + "." + strconv.Itoa(ueIpList[1]) + "." + strconv.Itoa(ueIpList[2]) + "." + strconv.Itoa(ueIpList[3])
	return ueIp
}

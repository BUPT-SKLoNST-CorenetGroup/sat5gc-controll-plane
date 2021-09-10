package message

import (
	"fmt"
	models "source/skl6g/nf_services/amf/models"
	"source/skl6g/nf_services/amf/namf_communication/handler"
	service "source/skl6g/utils/ngap/service"
)

//发送NGSetupResponse
func SendNGSetupResponse(ran *models.AMFRan) {
	handler.Logger.Info("[NGAP]send NGSetupResponse to " + ran.Conn.RemoteAddr().String())
	pdu, err := BuildNGSetupResponse()
	if err != nil {
		handler.Logger.Error("[NGAP]build NGSetupResponse error: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}

//发送InitialContextSetupRequest
func SendInitialContextSetupRequest(ran *models.AMFRan, ue *models.AMFUe, accessType models.AccessType, nasMsg []byte) {
	//handler.Logger.Info("[NGAP]send NGSetupResponse to " + ran.Conn.RemoteAddr().String())
	pdu, err := BuildInitialContextSetupRequest(ue, accessType, nasMsg)
	if err != nil {
		handler.Logger.Error("[NGAP]build NGSetupResponse error: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}

//发送DownLinkNASTransport
func SendDownLinkNASTransport(ran *models.AMFRan, ue *models.AMFUe, nasMsg []byte) {
	handler.Logger.Info("[NGAP]send DownLink NAS Transport to " + ran.Conn.RemoteAddr().String())
	pdu, err := BuildDownLinkNasTransport(ue, nasMsg)
	if err != nil {
		handler.Logger.Error("[NGAP]build DownLink NAS Transport err: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}

//发送PDUSessionResourceSetupRequest
func SendPDUSessionResourceSetupRequest(ran *models.AMFRan, ue *models.AMFUe, nasMsg []byte) {
	fmt.Println("I am in SendPDUSessionResourceSetupRequest")
	//handler.Logger.Info("[NGAP]send PDUSessionResourceSetupRequest to " + ran.Conn.RemoteAddr().String())
	pdu, err := BuildPDUSessionResourceSetupRequest(ue, nasMsg)
	if err != nil {
		handler.Logger.Error("[NGAP]build DL Nas Transport err: " + err.Error())
		return
	}
	fmt.Println()
	for _, y := range pdu {
		if y <= 0x0f {
			fmt.Printf("%x", 0)
		}
		fmt.Printf("%x", y)
	}
	service.Send2RAN(ran, pdu)
}

package handler

/*
#cgo LDFLAGS: -lngap
#include "../asn/NGAP-PDU.h"
#include "../ngapIE.h"
#include "../decode.h"
#include "../encode.h"
#include "../ngapMsg.h"
*/
import "C"
import (
	"source/src/skl6g/nf_services/amf/models"
	"source/src/skl6g/nf_services/amf/namf_communication/handler"
	smodels "source/src/skl6g/nf_services/smf/models"
	"strconv"
	"unsafe"
)

func HandlePDUSessionResourceSetupResponse(ran *models.AMFRan, pdu unsafe.Pointer) {
	handler.Logger.Info("HandlePDUSessionResourceSetupResponse")

	if ran == nil {
		handler.Logger.Error("[NGAP]ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		handler.Logger.Error("[NGAP]msg is nil")
		return
	}

	aMFUENGAPID := C.getInitialContextResponse_AMF_UE_NGAP_ID(msg)
	if aMFUENGAPID == nil {
		handler.Logger.Error("[NGAP]AMFUENGAPID is nil")
		return
	}

	//TO-DO: 判断 AMFUENGAPID是不是已经在对应的amfran中，如果不在则报错。

	rANUENGAPID := C.getInitialContextResponse_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		handler.Logger.Error("[NGAP]RANUENGAPID is nil")
		return
	}
	ranUE := handler.RANUEFindbyRANUENGAPID(ran, int64(*rANUENGAPID))
	if ranUE == nil {
		handler.Logger.Error("[NGAP]PDUSessionResourceSetupResponse : Can not find the RAN UE")
	}

	if ranUE != nil {
		handler.Logger.Debug("[NGAP]PDUSessionResourceSetupResponse: RAN UE NGAP ID = " + strconv.Itoa(int(ranUE.RanUeNgapId)))
		pDuSessionResourceSetupListSUResCount := int(C.getPDUSessionResourceSetupResponse_PDUSessionResourceSetupListSURes_count(msg))
		if pDuSessionResourceSetupListSUResCount != 0 {
			handler.Logger.Info("[NGAP]Send PDUSessionResourceSetupResponseTransfer to SMF")
			for i:=0; i< pDuSessionResourceSetupListSUResCount; i++ {
				pDUSessionResourceSetupResponseTransfer := C.getPDUSessionResourceSetupResponse_pDUSessionResourceSetupResponseTransfer(msg, C.int(i))
				pDUSessionID := C.getPDUSessionResourceSetupResponse_PDUSessionID(msg, C.int(i))

				PDUSessionResourceSetupResponseTransfer := C.GoStringN((*C.char)(unsafe.Pointer(pDUSessionResourceSetupResponseTransfer.buf)),(C.int)(pDUSessionResourceSetupResponseTransfer.size))
				PDUSessionID := int32(*pDUSessionID)
				err := handler.HandleUpdateSMContext(*ranUE, smodels.PDU_RES_SETUP_RSP, PDUSessionResourceSetupResponseTransfer, PDUSessionID)
				if err != nil {
					handler.Logger.Error("[NGAP]HandleUpdateSMContext error : " + err.Error())
					return
				}
				handler.Logger.Debug("只是防止未使用的变量错误："+strconv.Itoa(int(PDUSessionID)) + PDUSessionResourceSetupResponseTransfer)
			}

		}
	}
	return
}

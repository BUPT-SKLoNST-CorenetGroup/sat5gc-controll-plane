package handler

//
///********************************
//**             概要             **
//**  处理N2 Pdu Session Request  **
//*********************************/
//
///********************************
//**             标准流程          **
//**       Pdu会话建立 step 12     **
//**     N2 Pdu Session Request   **
//**           AMF--->RAN         **
//*********************************/
//import (
//	"go.uber.org/zap"
//	"source/skl6g/nf_services/amf/models"
//	"source/skl6g/utils/nas/message"
//	"source/skl6g/utils/nas/utils"
//)
//
////HandleN2PduSession customized
////功能:处理N2PduSession
//func HandleN2PduSession(ue *models.AMFUe, N1N2MessageTransferReqData models.N1N2MessageTransferReqData) {
//	Logger.Info("[AMF]Send N2 Message Transfer Request")
//	if err := message.SendDLNasTransport(ue, utils.PDUSessionEstablishmentAccept, N1N2MessageTransferReqData.N1MessageContainer.N1MessageContent.ContentId); err != nil {
//		Logger.Fatal("[AMF]Send N2 Pdu Session Request Failed", zap.Error(err))
//	} else {
//		Logger.Info("[AMF]Send N2 Message Transfer Request Succeed")
//	}
//}

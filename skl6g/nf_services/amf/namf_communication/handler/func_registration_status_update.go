package handler

/*
*用于registration_status_update的函数
 */
import (
	models2 "source/skl6g/nf_services/amf/models"
)

//来源:TS 29.518 5.2.2.2.2.1
//功能:释放所有的toReleaseSessionList 中的PDU会话
func ReleaseToReleaseSessionList(ToReleaseSessionList []int32) {
	//for _, x := range ToReleaseSessionList {
	//	ReleasePDUSession(x)
	//}
}

//来源:TS 29.518 5.2.2.2.2.1
//功能:释放PDU会话
func ReleasePDUSession(UeContextId string, PduSessionId int32) {
	delete(AMFContext.Ue[UeContextId].SmContextList, PduSessionId)
}

//来源:TS 29.518 5.2.2.2.2.1
//功能:判断是否发送包含MM和PDU的完整的UEContext
func SendCompleteUEContext(ueContextTransferReqData *models2.UeContextTransferReqData) bool {
	//根据TS29.518 UEContextTransfer 服务
	//如果reason == MOBI_REG && integrity check
	//说明返回的是包含MM和PDU的完整的UEContext
	if ueContextTransferReqData.Reason == models2.MOBI_REG && IntegrityCheck(ueContextTransferReqData) == nil {
		return true
	} else {
		return false
	}
}

//来源:TS 29.518 5.2.2.2.2.1
//功能:结束AM Policy Association 并且/或者 UE Policy Association
func TerminateAMPolicyAssociationOrAndUEPolicyAssociation() {
}

//来源:TS 29.518 5.2.2.2.2.1
//功能:移除individual ueContext resource
func ReleaseUEContextResource(ueContextId string, AccessType models2.AccessType) {
	//if AccessType == models.G3PP_ACCESS {
	//	delete(AMF.ListOfG3PPUe, ueContextId)
	//} else if AccessType == models.NON_3_GPP_ACCESS {
	//	delete(AMF.ListOfNon3GPPUe, ueContextId)
	//}
}

package handler

/*
*AMF的通用功能
 */
import (
	models2 "source/skl6g/nf_services/amf/models"
)

//GetAMFUe 来源:TS29518 5.2.2.2.1.1 2a 等价于GetUEContext
//功能:根据ueContextId得到对应的UEContext,ueContextId可能为5G-GUTI或SUPI
func GetAMFUe(UEContextId string, AccessType models2.AccessType) *models2.AMFUe {
	ue := AMFContext.Ue[UEContextId]
	if ue != nil && ue.AccessType[AccessType] == true {
		return ue
	}
	return nil
}

// TransferG5_GUTI customized
//功能:根据结构体G5_GUTI得到对应的string类型的G5_GUTI
func TransferG5_GUTI(G5_GUTI models2.G5_GUTI) string {
	return G5_GUTI.PlmnId.Mcc + G5_GUTI.PlmnId.Mnc + G5_GUTI.AmfId.AmfRegionId +
		G5_GUTI.AmfId.AmfSetId + G5_GUTI.AmfId.AmfPointer + G5_GUTI.Tmsi
}

// TransferSupi customized
//功能:根据结构体Supi得到对应的string类型的Supi
func TransferSupi(supi models2.Supi) string {
	return supi.PlmnId.Mcc + supi.PlmnId.Mnc + supi.Msin
}

//功能:根据结构体的AMFId得到对应得string类型的AMFId
func TransferAMFId(id models2.AmfId) string {
	return id.AmfRegionId + id.AmfSetId + id.AmfPointer
}

//功能:将AMFUe转化为UEContext
func TransferAMFUe2UEContext(amfUe *models2.AMFUe) *models2.UeContext {
	return &models2.UeContext{
		Supi:               amfUe.Supi,
		SupiUnauthInd:      amfUe.UnauthenticatedSupi,
		GpsiList:           []string{amfUe.Gpsi},
		Pei:                amfUe.Pei,
		SeafData:           amfUe.SeafData,
		SessionContextList: GetPduSessionList(amfUe),
	}
}

// GetUESuci customized
//功能:得到Old AMF返回给New AMF的UE的suci
func GetUESuci(ueContext *models2.UeContext) string {
	return ""
}

// SaveUEContext customized
//功能:保存请求得到的UEContext
func SaveUEContext(ueContextID string, ueContext *models2.UeContext, accessType models2.AccessType) {
	//if accessType == models.G3PP_ACCESS {
	//	AMF.ListOfG3PPUe[ueContextID] = ueContext
	//} else if accessType == models.NON_3_GPP_ACCESS {
	//	AMF.ListOfNon3GPPUe[ueContextID] = ueContext
	//}
}

// GetPduSessionList 来源:TS29518 5.2.2.2.1.1 2a
//功能:得到UE的pdu会话列表
func GetPduSessionList(amfUe *models2.AMFUe) []models2.PduSessionContext {
	pduSessionContext := make([]models2.PduSessionContext, 0)
	if amfUe == nil || amfUe.SmContextList == nil {
		return nil
	}
	for _, y := range amfUe.SmContextList {
		pduSessionContext = append(pduSessionContext, *y.PduSessionContext)
	}
	return pduSessionContext
}

// GetSnssai 来源:TS29.502 4.3.2.2
//功能:AMF从现有的Allowed NSSAI中确定一个服务PLMN的S-NSSAI
func GetSnssai() models2.Snssai {
	return AMFContext.AllowedNssai[0]
}

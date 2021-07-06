package handler

/*
*AMF的通用功能
 */
import ()

//来源:TS29518 5.2.2.2.1.1 2a
//功能:根据ueContextId得到对应的UEContext,ueContextId可能为5G-GUTI或SUPI
func GetUEContext(UEContextId string, AccessType models.AccessType) *models.UeContext {
	if UEContext, ok := AMF.ListOfG3PPUe[UEContextId]; AccessType == models.G3PP_ACCESS && ok {
		return UEContext
	} else if UEContext, ok = AMF.ListOfNon3GPPUe[UEContextId]; AccessType == models.NON_3_GPP_ACCESS && ok {
		return UEContext
	} else {
		return nil
	}
}

//customized
//功能:根据结构体G5_GUTI得到对应的string类型的G5_GUTI
func TransferG5_GUTI(G5_GUTI models.G5_GUTI) string {
	return G5_GUTI.PlmnId.Mcc +
		G5_GUTI.PlmnId.Mnc +
		G5_GUTI.AmfId.AmfRegionId +
		G5_GUTI.AmfId.AmfSetId +
		G5_GUTI.AmfId.AmfPointer +
		G5_GUTI.Tmsi
}

//customized
//功能:根据结构体Supi得到对应的string类型的Supi
func TransferSupi(supi models.Supi) string {
	return supi.PlmnId.Mcc +
		supi.PlmnId.Mnc +
		supi.Msin
}

//customized
//功能:得到Old AMF返回给New AMF的UE的suci
func GetUESuci(ueContext *models.UeContext) string {
	return ""
}

//customized
//功能:保存请求得到的UEContext
func SaveUEContext(ueContextID string, ueContext *models.UeContext, accessType models.AccessType) {
	if accessType == models.G3PP_ACCESS {
		AMF.ListOfG3PPUe[ueContextID] = ueContext
	} else if accessType == models.NON_3_GPP_ACCESS {
		AMF.ListOfNon3GPPUe[ueContextID] = ueContext
	}
}

//来源:TS29518 5.2.2.2.1.1 2a
//功能:得到UE的pdu会话列表
func GetPduSessionList(UEContextId string) []models.PduSessionContext {
	var ListOfPduSessionId []int32
	var ListOfPduSessionContext []models.PduSessionContext
	for x, y := range AMF.ListOfPduSessionUE {
		if y == UEContextId {
			ListOfPduSessionId = append(ListOfPduSessionId, x)
		}
	}
	for _, y := range ListOfPduSessionId {
		ListOfPduSessionContext = append(ListOfPduSessionContext, *AMF.ListOfPduSessionContext[y])
	}
	return ListOfPduSessionContext
}

//来源:TS29.502 4.3.2.2
//功能:AMF从现有的Allowed NSSAI中确定一个服务PLMN的S-NSSAI
func GetSnssai() models.Snssai {
	return AMF.AllowedNssai[0]
}

package handler
/*
*AMF的通用功能
 */
import (
	"../../models"
)
//来源:TS29518 5.2.2.2.1.1 2a
//功能:根据ueContextId得到对应的UEContext,ueContextId可能为5G-GUTI或SUPI
func GetUEContext(UEContextId string,AccessType models.AccessType)*models.UeContext{
	if UEContext,ok := AMF.ListOfG3PPUe[UEContextId];AccessType == models.G3PP_ACCESS && ok{
		return UEContext
	}else if UEContext,ok = AMF.ListOfNon3GPPUe[UEContextId];AccessType == models.NON_3_GPP_ACCESS && ok{
		return UEContext
	}else{
		return nil
	}
}

//customized
//功能:根据registration request得到对应的5g-guti
func GetG5_GUTI(RegistrationRequest  models.RegistrationRequest)string{
	G5_GUTI := RegistrationRequest.G5_GUTI.PlmnId.Mcc +
				RegistrationRequest.G5_GUTI.PlmnId.Mnc +
				RegistrationRequest.G5_GUTI.AmfId.AmfRegionId +
				RegistrationRequest.G5_GUTI.AmfId.AmfSetId +
				RegistrationRequest.G5_GUTI.AmfId.AmfPointer +
				RegistrationRequest.G5_GUTI.Tmsi
	return G5_GUTI
}

//来源:TS29518 5.2.2.2.1.1 2a
//功能:得到UE的pdu会话列表
func GetPduSessionList(UEContextId string)[]models.PduSessionContext{
	var ListOfPduSessionId []int32
	var ListOfPduSessionContext []models.PduSessionContext
	for x,y := range AMF.ListOfPDUSessionUE{
		if y == UEContextId{
			ListOfPduSessionId = append(ListOfPduSessionId,x)
		}
	}
	for _,y := range ListOfPduSessionId{
		ListOfPduSessionContext = append(ListOfPduSessionContext,*AMF.ListOfPduSessionContext[y])
	}
	return ListOfPduSessionContext
}
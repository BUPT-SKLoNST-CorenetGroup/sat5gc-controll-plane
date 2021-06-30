package services

import "../../models"
var smContextStruct models.SmContextStruct

func Init(){
	smContextStruct.SmContextId = make(map[string] *models.SmContext)
	smContextStruct.PduSessionId = make(map[int32] string)
}

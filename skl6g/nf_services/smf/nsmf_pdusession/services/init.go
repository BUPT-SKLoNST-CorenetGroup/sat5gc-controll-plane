package services

import (
	models2 "source/skl6g/nf_services/smf/models"
)

var smContextStruct models2.SmContextStruct

func Init() {
	smContextStruct.SmContextId = make(map[string]*models2.SmContext)
	smContextStruct.PduSessionId = make(map[int32]string)
}

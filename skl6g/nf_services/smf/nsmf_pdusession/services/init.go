package services

import (
	"source/skl6g/nf_services/smf/models"
	"source/skl6g/nf_services/smf/smcontext"
)
var smContextStruct models.SmContextStruct

func Init(){
	smContextStruct.SmContextId = make(map[string] *models.SmContext)
	smContextStruct.PduSessionId = make(map[int32] string)
	//smContextStruct.LocalSEID = make(map[uint64] *smcontext.SmContext)
	smContextStruct.NodeId = make(map[string] *smcontext.PfcpContext)
}

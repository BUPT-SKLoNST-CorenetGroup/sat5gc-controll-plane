package services

import (
	"../../models"
	"../../smcontext"
)
var smContextStruct models.SmContextStruct

func Init(){
	smContextStruct.SmContextId = make(map[string] *models.SmContext)
	smContextStruct.PduSessionId = make(map[int32] string)
	//smContextStruct.LocalSEID = make(map[uint64] *smcontext.SmContext)
	smContextStruct.NodeId = make(map[string] *smcontext.PfcpContext)
}

package handler

//TS 29.518 5.2.2.2.2.1 释放PDU会话
func ReleasePDUSession(a int32)error{
	return nil
}
//TS 29.518 5.2.2.2.2.1 判断是否发送包含MM和PDU的完整的UEContext
func SendCompleteUEContext()bool{
	return false
}
//TS 29.518 5.2.2.2.2.1 结束AM Policy Association 并且/或者 UE Policy Association
func TerminateAMPolicyAssociationOrAndUEPolicyAssociation(){
}
//TS 29.518 5.2.2.2.2.1 移除individual ueContext resource
func RemoveIndividualUEContextResource(){}
//TS 29.518 5.2.2.2.2.1 保持仅含有non-3GPP接入相关的MM和PDU的UEContext
func Keepnon_3GPPMMPDUUEContext(){}
//TS 29.518 5.2.2.2.2.1 保持UEContext，好像没有发生transfer
func keepUEContext(){}
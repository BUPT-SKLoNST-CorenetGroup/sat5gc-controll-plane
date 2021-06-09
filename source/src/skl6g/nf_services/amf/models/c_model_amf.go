package models
type AMFInfo struct {
	ListOfG3PPUe map[string] *UeContext
	ListOfNon3GPPUe map[string] *UeContext
	AmfId AmfId
	PlmnId PlmnId
	//用于Old AMF保存UEContextTransfer服务中传入的UeContextTransferReqData
	ListOfUeContextTransferReqData map[string] *UeContextTransferReqData
	//PDU会话对应的UE
	ListOfPDUSessionUE map[int32]string
	//PDU会话列表
	ListOfPduSessionContext map[int32] *PduSessionContext
	//Allowed Nssai
	AllowedNssai []Snssai
	//pdu session 对应的smfid
	ListOfSmfId map[int32]string
}
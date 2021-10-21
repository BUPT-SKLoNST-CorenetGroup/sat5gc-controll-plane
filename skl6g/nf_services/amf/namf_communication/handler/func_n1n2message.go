package handler

import (
	models2 "source/skl6g/nf_services/amf/models"
)

//TS 29.518 5.2.2.3.1.2 更新UE上下文
func UpdateUEContext() {}

//TS 29.518 5.2.2.3.1.2 存储N1N2信息
func StoreN1N2Information() {}

//TS 29.518 5.2.2.3.1.2 UE是否不可达
func UEIsUnReachable() bool { return false }

//TS 29.518 5.2.2.3.1.2 AMF初始化和UE/RAN的通信
func InitCommunicationWithUE5GAN() {}

//TS 29.518 5.2.2.3.1.2 AMF在回复的Location头部中提供资源的URI，包含有存储的N1N2信息
func AMFProvideURIInLocation() {}

//TS 29.518 5.2.2.3.1.2 判断UE的状态
func GetUEState(amfUe *models2.AMFUe, AccessType string) string { return "CM-IDLE" }

//TS 29.518 5.2.2.3.1.2 判断异步类型通信是否被唤起且未寻呼UE
func InvokedAsynchronousTypeCommunication() bool { return false }

//TS 29.518 5.2.2.3.1.2 当UE处于CM-IDLE状态且可达3GPP接入，发起寻呼
func PagingIssuedUEInCMIDLEReachableFor3GPPAccess() bool { return false }

//TS 29.518 5.2.2.3.1.2 调用者（如SMF）请求只发送没有任何相关N2 SM信息的N1 NAS SM 信息
func OnlyN1NASSMmessageWithoutAssociatedN2SMInformation(N1N2MessageTransferReqData models2.N1N2MessageTransferReqData) bool {
	//if N1N2MessageTransferReqData.N1MessageContainer != (models2.N1MessageContainer{}) &&
	//	N1N2MessageTransferReqData.N2InfoContainer.SmInfo == (models2.N2SmInformation{}) {
	//	return true
	//} else {
	//	return false
	//}
	return false
}

//TS 29.518 5.2.2.3.1.2 判断当前pdu会话的接入类型
func GetCurrentPDUSessionAccessType() string { return "3GPP" }

//TS 29.518 5.2.2.3.1.2 通过3GPP接入初始化N1 NAS SM message
func InitN1NASSMmessageVia3GPPAccess() {}

//TS 29.518 5.2.2.3.1.2 执行了NAS Notification 程序
func ExecuteNASNotificationProcedure() bool { return false }

//TS 29.518 5.2.2.3.1.2 存储3GPP接入相关的N1/N2信息
func StoreN1N2InformationRelatedTo3GPPAccess() {}

//TS 29.518 5.2.2.3.1.2 存储与非3GPP接入N1 NAS SM信息
func StoreN1NASSMInformationRelatedToNon_3GPPaccess() {}

//TS 29.518 5.2.2.3.1.2 UE用List Of Allowed PDU Sessions作为回复
func UEResponseLOAPS() bool { return false }

//TS 29.518 5.2.2.3.1.2 N2信息的非3GPP的PDU会话是否在列表中
func Non_3GPPPDUSessionOfN2InformationIsInTheList() bool { return false }

//TS 29.518 5.2.2.3.1.2 通知唤起服务操作的SMF，PDU会话的接入类型可以由非3GPP接入变为3GPP接入
func InformSMFWhichInvokedTheServiceOperation() {}

//TS 29.518 5.2.2.3.1.2 传呼已经失败
func PagingHasFailed() bool { return false }

//TS 29.518 5.2.2.3.1.2 NAS Notification已经失败
func NASNotificationHasFailed() bool { return false }

//TS 29.518 5.2.2.3.1.2 得到NF提供的Notification URI
func GetNotificationURI() bool { return false }

//TS 29.518 5.2.2.3.1.2 通知唤起服务的NF
func InformNFWhichInvokedTheServiceOperation() {}

/*4xx错误处理部分*/
//已经存在进行中的更高或同等优先级的传呼程序
func AlreadyExistOngoingHigherORSamePriorityPagingProcedure() bool { return false }

//已经有正在进行的注册程序
func ExistOngoingRegistrationProcedure() bool { return false }

//请求要转移N2 PDU Session Resource Modify Request to a 5G-AN
func TransferN2PDUSessionResourceModifyRequestTo5GAN() bool { return false }

//请求要转移N2 PDU Session Resource Release Command to a 5G-AN
func TransferN2PDUSessionResourceReleaseCommandTo5GAN() bool { return false }

//有一个进行中的Xn handover
func ExistOngoingXnHandoverProcedure() bool { return false }

//有一个进行中的N2 handover
func ExistOngoingN2HandoverProcedure() bool { return false }

//由于存在进行中的handover，AMF拒绝这个request
func AMFRejectsTheRequestDueToTheOngoingHandover() bool { return false }

//得到rat类型
func GetRatType() models2.RatType { return models2.NBIOT }

//UE已经有2个带有活动的用户面资源的PDU会话
func GetUEActivePDUSessionsSum() int { return 1 }

//UE处于Non-Allowed Area
func UEIsInNonAllowedArea() bool { return false }

//服务请求不适用于监管优先服务
func ServiceRequestIsNotForRegulatoryPrioritizedService() bool { return true }

//调用者NF请求发送N1 LPP消息给UE
func NFSendN1LPPMessageToUe() bool { return false }

//UE声明在注册阶段不支持N1模式的LPP
func UESupportLPPInN1Mode() bool { return false }

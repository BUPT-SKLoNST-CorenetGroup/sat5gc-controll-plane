#pragma once

#include <string.h>
#include <asn_application.h>
#include <NGAP-PDU.h>
#include <ProcedureCode.h>
#include <InitiatingMessage.h>
#include <SuccessfulOutcome.h>
#include <UnsuccessfulOutcome.h>
#include <ProtocolIE-Field.h>
#include <ProtocolIE-ID.h>
#include <NGSetupResponse.h>
#include <PLMNSupportItem.h>
#include <OCTET_STRING.h>
#include <ServedGUAMIItem.h>
#include <asn_SET_OF.h>
#include <SliceSupportItem.h>
#include <DownlinkNASTransport.h>
#include <AllowedNSSAI-Item.h>
#include <PDUSessionResourceSetupRequest.h>
#include <PDUSessionResourceSetupItemSUReq.h>
#include <PDUSessionResourceSetupRequestTransfer.h>
#include <GTP-TEID.h>
#include <QosFlowSetupRequestItem.h>
#include <QosFlowLevelQosParameters.h>
#include <NonDynamic5QIDescriptor.h>
#include <QosCharacteristics.h>
#include <NonDynamic5QIDescriptor.h>
#include <FiveQI.h>
#include "./utils/utils.h"
#include <GTPTunnel.h>
#include "encode.h"


//功能：根据messageType获取procedurePresent的值
//返回值：procedurePresent值
//参数：ngap pdu type，messagetype
int getProcedurePresent(int NgapPduType, enum NGAPMessageType msgType);

//功能：根据msgType向对应的pduValue中加入ie,默认ie顺序正确
//返回值：无
//参数：pduValue，ie ,messagetype
void addProtocolIE(void *pduValue, void *IE, enum NGAPMessageType msgType);

//功能：根据messageType获取ProcedureCriticality的值
//返回值：ProcedureCriticality的值
//参数：ngap pdu type，messagetype
Criticality_t getProcedureCriticality(int NgapPduType, enum NGAPMessageType msgType);

//功能：根据messageType新建一个NGAP
//返回值：指向initatingMessage/succsessfuloutcome/unsuccessfuloutcome 的指针
//参数：ngap pdu type， procedureCode，messageType，指向ngap pdu中对应value的指针（未分配内存）
void *
newDescFromMessageType(int NgapPduType, ProcedureCode_t procedureCode, enum NGAPMessageType msgType, void **pDesc);

//功能：根据ngap pdu type，procedure code, messageType, IEs新建一个NGAP PDU, 默认IEs符合ASN definition order
//返回值：指向NGAP PDU的指针
//参数：ngap pdu type， procedureCode，messageType，IE的指针数组，IEs数组长度
NGAP_PDU_t *
newNgapMsgPDU(int NgapPduType, ProcedureCode_t procedureCode, enum NGAPMessageType msgType, void *IEs[], int length);

//功能：生成对应的NGSetupResponse
//返回值：指向NGAP_PDU_t的指针
//参数:len一定要填写
NGAP_PDU_t *newNGSetupResponse(ServedGUAMIItem_t *servedGuamiItem[], int servedGuamiLen, const char *AMFName,
                               RelativeAMFCapacity_t relativeAMFCapacity, PLMNSupportItem_t *PLMNSupportItem[],
                               int PLMNSupportLen);


//功能：go语言调用的函数，创建NGSetupResponse的NGAP消息
//返回值：指向NGAP PDU的指针
//参数：相同前缀的值一定要保证是相互对应的，否则会出错。guami开头的数组长度都应该一样。
//plmnSupportLen为plmnSupport_plmnidentity[]长度
//plmnSupport_sliceSupportLen指的是每一个plmnidentity支持多少个SliceSupprotItem，该item按顺序存储在nssai[]中
//38.413规定 PLMN Support Item不超过12， Served GUAMI Item不超过256，SliceSupprotItem不超过1024，但是本函数不做检查。
NGAP_PDU_t *go_buildNGSetupResponse(const char *amfName,
                                    ngap_PLMNIDENTITY guami_plmnidentity[], int guami_amfRegionID[],
                                    int guami_amfSetID[], int guami_amfPointer[], int guamiLen,
                                    long relativeAMFCapacity,
                                    ngap_PLMNIDENTITY plmnSupport_plmnidentity[], int plmnSupportLen,
                                    const int plmnSupport_sliceSupportLen[], ngap_NSSAI nssai[]);

//功能：生成对应的DownlinkNASTransport
//返回值：指向NGAP_PDU_t的指针
//参数:
NGAP_PDU_t *newDownlinkNASTransport(int64_t amfUeNgapId, uint64_t ranUeNgapId, const char *nasPdu, int nasLen);

//功能：go语言调用的函数，创建DownlinkNASTransport的NGAP消息
//返回值：指向NGAP_PDU_t的指针
//参数:
NGAP_PDU_t *go_buildDownlinkNASTransport(int64_t amfUeNgapId, uint64_t ranUeNgapId, const char *nasPdu, int nasLen);

//功能：生成对应的InitialContextSetupRequest
//返回值：指向NGAP_PDU_t的指针
//参数:
NGAP_PDU_t *
newInitialContextSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, ngap_PLMNIDENTITY guami_plmnidentity,
                              int guami_amfRegionID, int guami_amfSetID, int guami_amfPointer,
                              ngap_NSSAI *AllowedNssai, int AllowedNssaiLen, int NEA1, int NEA2, int NEA3, int NIA1,
                              int NIA2, int NIA3, int EEA1, int EEA2, int EEA3, int EIA1, int EIA2, int EIA3,
                              uint8_t *securityKey, ngap_PLMNIDENTITY servingPLMN, uint64_t maskedIMEISV,
                              const char *nasPdu, int nasLen);


//功能：go语言调用的函数，创建InitialContextSetupRequest的NGAP消息
//返回值：指向NGAP_PDU_t的指针
//参数:
NGAP_PDU_t *
go_buildInitialContextSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, ngap_PLMNIDENTITY guami_plmnidentity,
                                   int guami_amfRegionID, int guami_amfSetID, int guami_amfPointer,
                                   ngap_NSSAI *AllowedNssai, int AllowedNssaiLen, int NEA1, int NEA2, int NEA3,
                                   int NIA1, int NIA2, int NIA3, int EEA1, int EEA2, int EEA3, int EIA1, int EIA2,
                                   int EIA3, uint8_t *securityKey, ngap_PLMNIDENTITY servingPLMN,
                                   uint64_t maskedIMEISV, const char *nasPdu, int nasLen);

//参数可以再斟酌一下,特别是pduSessionResourceSetupRequestTransfer ：未完成
NGAP_PDU_t *newPDUSessionResourceSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, long *pduSessionId,
                                              const char **pDUSessionNAS_PDU, int *nasLen, ngap_NSSAI *snssai,
                                              OCTET_STRING_t **pduSessionResourceSetupRequestTransfer,
                                              int PDUSessionResourceSetupRequestListSUReqLen);

//暂时只支持qosCharacteristic中的Dynamic5QI参数,
int
buildPDUSessionResourceSetupRequestTransfer(OCTET_STRING_t *result, const uint8_t *transportLayerAddress,
                                            const uint8_t *gtpTEID, PDUSessionType_t pduSessionType,
                                            QosFlowIdentifier_t *qosFlowIdentifier, FiveQI_t *fiveQI,
                                            PriorityLevelARP_t *priorityLevelArp,
                                            Pre_emptionCapability_t *preEmptionCapability,
                                            Pre_emptionVulnerability_t *preEmptionVulnerability,
                                            int qosFlowSetupRequestLen);

NGAP_PDU_t *go_buildPDUSessionResourceSetupRequest(long amfUeNgapId, unsigned long ranUeNgapId, long *pduSessionId,
                                                   const char **pDUSessionNAS_PDU, int *nasLen, ngap_NSSAI *snssai,
                                                   const uint8_t **transportLayerAddress, const uint8_t **gtpTEID,
                                                   long *pduSessionType,
                                                   long **qosFlowIdentifier,
                                                   long **fiveQI,
                                                   long **priorityLevelArp,
                                                   long **preEmptionCapability,
                                                   long **preEmptionVulnerability,
                                                   int *qosFlowSetupRequestLen,
                                                   int PDUSessionResourceSetupRequestListSUReqLen);
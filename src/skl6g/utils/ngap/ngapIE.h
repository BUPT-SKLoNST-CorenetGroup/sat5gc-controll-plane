#pragma once
#include <asn_application.h>
#include <ProtocolIE-Field.h>
#include <ProtocolIE-ID.h>
#include <ServedGUAMIItem.h>
#include <NGAP-PDU.h>
#include <InitiatingMessage.h>
#include <SuccessfulOutcome.h>
#include "./asn/asn_application.h"
#include "./asn/asn_codecs.h"
#include "./asn/per_decoder.h"
#include "./asn/NGAP-PDU.h"
#include "decode.h"
#include "utils/utils.h"
#include "asn/ProtocolIE-ID.h"
#include "asn/GlobalGNB-ID.h"
#include "asn/SupportedTAList.h"


void * getNGSetupRequestProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getNGSetupResponseProtocolIE(SuccessfulOutcome_t *msg, ProtocolIE_ID_t id);

void * getInitialUEMessageProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getDownlinkNASTransportProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getUplinkNASTransportProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getInitialContextSetupRequestProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getInitialContextSetupResponseProtocolIE(SuccessfulOutcome_t *msg, ProtocolIE_ID_t id);

void * getPDUSessionResourceSetupRequestProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getPDUSessionResourceSetupResponseProtocolIE(SuccessfulOutcome_t *msg, ProtocolIE_ID_t id);

long getInitiatingMessageProcedureCode(NGAP_PDU_t *pdu);

long getSuccessfulOutcomeProcedureCode(NGAP_PDU_t *pdu);

ngap_PLMNIDENTITY *getNGSetupRequest_GlobalGNBID_PLMNIdentity(NGAP_PDU_t *pdu);

unsigned char *getNGSetupRequest_GlobalGNBID_gnbId(NGAP_PDU_t *pdu);

<<<<<<< HEAD
SupportedTAList_t *getNGSetupRequest_SupportedTAList(NGAP_PDU_t *pdu);
=======
PLMNIdentity_t *getNGSetupRequest_GlobalGNBID_gnbIdtest(NGAP_PDU_t *pdu);

int getPduPresent(NGAP_PDU_t *pdu);
>>>>>>> a7b801014642e31a1569eb0c15cee29d3f37612f

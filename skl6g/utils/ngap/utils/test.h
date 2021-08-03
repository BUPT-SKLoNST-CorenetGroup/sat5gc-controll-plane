//
// Created by accel on 2021/6/5.
//

#ifndef NGAP_TEST_H
#define NGAP_TEST_H
#include <stdio.h>
#include <SliceSupportItem.h>
#include "../encode.h"
#include "../ngapMsg.h"
#include "utils.h"
#include <S-NSSAI.h>
#include <aper_encoder.h>
#include <malloc.h>

void testBuildPlmnIdentity();

void testSetAmfRegionID();

void testSetAmfSetID();

void testSetAmfPointer();

void testSetSd();

void testSetSst();

NGAP_PDU_t *test_go_buildNGSetupResponse();

NGAP_PDU_t *test_go_buildDowmlinkTransport();

void testSetNREncryptionAlgorithms();

void testSetNRIntegrityProtectionAlgorithms();

void testSetEUTRAEncryptionAlgorithms();

void testSetEUTRAIntegrityProtectionAlgorithms();

void testSetSecurityKey();

void testSetMaskedIMEISV();

NGAP_PDU_t *test_go_buildInitialContextSetupRequest();

void test_buildPDUSessionResourceSetupRequestTransfer();

NGAP_PDU_t *test_go_buildPDUSessionResourceSetupRequest();

#endif //NGAP_TEST_H

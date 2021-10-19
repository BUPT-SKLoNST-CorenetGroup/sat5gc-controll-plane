//
// Created by accel on 2021/6/5.
//
#include "test.h"

void testBuildPlmnIdentity() {
    OCTET_STRING_t *testplmnIdentity = (OCTET_STRING_t *) calloc(1, sizeof(OCTET_STRING_t));
    const char *mcc = "208";
    const char *mnc = "93";
    setPlmnIdentity(testplmnIdentity, mcc, 3, mnc, 2);

    printf("%x %x %x", *testplmnIdentity->buf, *(testplmnIdentity->buf + 1), *(testplmnIdentity->buf + 2));
    fflush(stdout);
}

void testSetAmfRegionID() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    setAmfRegionID(test, 202);
    printf("%x", *test->buf);
    fflush(stdout);
}

void testSetAmfSetID() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    setAmfSetID(test, 1016);
    printf("%x %x", *test->buf, *(test->buf + 1));
    fflush(stdout);
}

void testSetAmfPointer() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    setAmfPointer(test, 9);
    printf("%x ", *test->buf);
    fflush(stdout);
}

void testSetSd() {
    OCTET_STRING_t *test = (OCTET_STRING_t *) calloc(1, sizeof(OCTET_STRING_t));
    setSd(test, "010203", 6);
    printf("%x %x %x", *test->buf, *(test->buf + 1), *(test->buf + 2));
    fflush(stdout);
}

void testSetSst() {
    OCTET_STRING_t *test = (OCTET_STRING_t *) calloc(1, sizeof(OCTET_STRING_t));
    setSst(test, "01", 2);
    printf("%x", *test->buf);
    fflush(stdout);
}

NGAP_PDU_t *test_go_buildNGSetupResponse() {
    const char *amfName = "AMF";
    ngap_PLMNIDENTITY plmnidentity1[1];
    plmnidentity1[0].MCC = "208";
    plmnidentity1[0].MCCLen = 3;
    plmnidentity1[0].MNCLen = 2;
    plmnidentity1[0].MNC = "93";
    int amfRegionID[1] = {202};
    int amfSetID[1] = {1016};
    int amfPointerID[1] = {0};
    long relativeAMFCapacity = 255;

    ngap_PLMNIDENTITY plmnidentity2[1];
    plmnidentity2[0].MCC = "208";
    plmnidentity2[0].MCCLen = 3;
    plmnidentity2[0].MNCLen = 2;
    plmnidentity2[0].MNC = "93";

    int plmnSupport_sliceSupportLen[1] = {2};
    ngap_NSSAI nssai1 = {.SST = "01", .SSTLen = 2, .SD = "010203", .SDLen = 6};
    ngap_NSSAI nssai2 = {.SST = "01", .SSTLen = 2, .SD = "112233", .SDLen = 6};
    ngap_NSSAI nssai[2] = {nssai1, nssai2};

    NGAP_PDU_t *test;
    test = go_buildNGSetupResponse(amfName,
                                   plmnidentity1, amfRegionID, amfSetID, amfPointerID, 1,
                                   relativeAMFCapacity,
                                   plmnidentity2, 1, plmnSupport_sliceSupportLen, nssai);
    return test;
}

NGAP_PDU_t *test_go_buildDowmlinkTransport() {
    int64_t amfuengapid = 1;
    uint64_t ranuengapid = 1;
    const char *nasPdu = "123456789123456789";
    NGAP_PDU_t *test;
    test = go_buildDownlinkNASTransport(amfuengapid, ranuengapid, nasPdu, 0);
    return test;
}

void testSetEUTRAIntegrityProtectionAlgorithms() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    setEUTRAIntegrityProtectionAlgorithms(test, 0, 0, 0);
    printf("%x", *test->buf);
    fflush(stdout);
}

void testSetEUTRAEncryptionAlgorithms() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    setEUTRAEncryptionAlgorithms(test, 0, 0, 0);
    printf("%x", *test->buf);
    fflush(stdout);
}

void testSetNRIntegrityProtectionAlgorithms() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    setNRIntegrityProtectionAlgorithms(test, 0, 0, 0);
    printf("%x", *test->buf);
    fflush(stdout);
}

void testSetNREncryptionAlgorithms() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    setNREncryptionAlgorithms(test, 0, 0, 0);
    printf("%x", *test->buf);
    fflush(stdout);
}

void testSetSecurityKey() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    uint8_t buffer[32] = {0xb1, 0xbc, 0x97, 0xf5, 0x7f, 0x6e, 0x5e, 0xb4, 0x0a, 0xef, 0x75, 0x2c, 0xf3, 0x48, 0xd5,
                          0x4f, 0x3d, 0xca, 0x4b, 0x35, 0xa1, 0x51, 0xbc, 0xfc, 0x34, 0x1c, 0x05, 0x44, 0xa0, 0xad,
                          0x95, 0xc7};
    setSecurityKey(test, buffer);
    for (int i = 0; i < 32; i++) {
        printf(" %x ", test->buf[i]);
    }
    fflush(stdout);
}

NGAP_PDU_t *test_go_buildInitialContextSetupRequest() {
    int64_t amfUeNgapId = 1;
    uint64_t ranUeNgapId = 1;
    ngap_PLMNIDENTITY guami_plmnidentity;
    guami_plmnidentity.MCC = "208";
    guami_plmnidentity.MCCLen = 3;
    guami_plmnidentity.MNCLen = 2;
    guami_plmnidentity.MNC = "93";
    int guami_amfRegionID = 202;
    int guami_amfSetID = 1016;
    int guami_amfPointer = 0;

    ngap_NSSAI nssai1 = {.SST = "01", .SSTLen = 2, .SD = "010203", .SDLen = 6};
    ngap_NSSAI AllowedNssai[1] = {nssai1};
    int AllowedNssaiLen = 1;

    int NEA1 = 0;
    int NEA2 = 0;
    int NEA3 = 0;
    int NIA1 = 0;
    int NIA2 = 0;
    int NIA3 = 0;
    int EEA1 = 0;
    int EEA2 = 0;
    int EEA3 = 0;
    int EIA1 = 0;
    int EIA2 = 0;
    int EIA3 = 0;
    uint8_t securityKey[32] = {0xb1, 0xbc, 0x97, 0xf5, 0x7f, 0x6e, 0x5e, 0xb4, 0x0a, 0xef, 0x75, 0x2c, 0xf3, 0x48, 0xd5,
                               0x4f, 0x3d, 0xca, 0x4b, 0x35, 0xa1, 0x51, 0xbc, 0xfc, 0x34, 0x1c, 0x05, 0x44, 0xa0, 0xad,
                               0x95, 0xc7};
    ngap_PLMNIDENTITY servingPLMN = {.MCC = "208", .MCCLen = 3, .MNC = "93", .MNCLen = 2};
    uint64_t maskedIMEISV = 0x4370816125ffff51;
    const char *nasPdu = "7e0243b81cd7017e0042010177000b0202f839cafe000000000154070002f839000001150504010102035e010616012c";

    NGAP_PDU_t *test;
    test = go_buildInitialContextSetupRequest(amfUeNgapId,
                                              ranUeNgapId,
                                              guami_plmnidentity, guami_amfRegionID, guami_amfSetID, guami_amfPointer,
                                              AllowedNssai, AllowedNssaiLen,
                                              NEA1, NEA2, NEA3, NIA1, NIA2, NIA3,
                                              EEA1, EEA2, EEA3, EIA1, EIA2, EIA3,
                                              securityKey,
                                              servingPLMN,
                                              maskedIMEISV,
                                              nasPdu, 96);
    return test;
}

void testSetMaskedIMEISV() {
    BIT_STRING_t *test = (BIT_STRING_t *) calloc(1, sizeof(BIT_STRING_t));
    uint64_t buffer = 0x4370816125ffff51;
    setMaskedIMEISV(test, buffer);
    for (int i = 0; i < 8; i++) {
        printf(" %x ", test->buf[i]);
    }
    fflush(stdout);
}

void test_buildPDUSessionResourceSetupRequestTransfer() {
    OCTET_STRING_t *result = (OCTET_STRING_t *) calloc(1, sizeof(OCTET_STRING_t));
    const uint8_t transportLayerAddress[4] = {0x7f, 0x00, 0x00, 0x08};
    uint8_t gtpTEID[4];
    gtpTEID[0] = 0;
    gtpTEID[1] = 0;
    gtpTEID[2] = 0;
    gtpTEID[3] = 1;

    PDUSessionType_t pduSesssionType = 0;
    QosFlowIdentifier_t qosFlowIdentifier[1];
    qosFlowIdentifier[0] = 0;
    FiveQI_t fiveQi[1];
    fiveQi[0] = 9;
    PriorityLevelARP_t priorityLevelArp[1];
    priorityLevelArp[0] = 15;
    Pre_emptionCapability_t preEmptionCapability[1];
    preEmptionCapability[0] = 0;
    Pre_emptionVulnerability_t preEmptionVulnerability[1];
    preEmptionVulnerability[0] = 0;

    if (buildPDUSessionResourceSetupRequestTransfer(result, transportLayerAddress, gtpTEID, pduSesssionType,
                                                    qosFlowIdentifier, fiveQi, priorityLevelArp, preEmptionCapability,
                                                    preEmptionVulnerability, 1) < 0) {
        fprintf(stderr, "build error");
    }

    for (int i = 0; i < result->size; i++) {
        printf(" %x ", result->buf[i]);
    }
    fflush(stdout);
}

NGAP_PDU_t *test_go_buildPDUSessionResourceSetupRequest() {
    OCTET_STRING_t *result = (OCTET_STRING_t *) calloc(1, sizeof(OCTET_STRING_t));
    const uint8_t transportLayerAddress[4] = {0x7f, 0x00, 0x00, 0x08};
    uint8_t gtpTEID[4];
    gtpTEID[0] = 0;
    gtpTEID[1] = 0;
    gtpTEID[2] = 0;
    gtpTEID[3] = 1;

    PDUSessionType_t pduSesssionType = 0;
    QosFlowIdentifier_t qosFlowIdentifier[1];
    qosFlowIdentifier[0] = 0;
    FiveQI_t fiveQi[1];
    fiveQi[0] = 9;
    PriorityLevelARP_t priorityLevelArp[1];
    priorityLevelArp[0] = 15;
    Pre_emptionCapability_t preEmptionCapability[1];
    preEmptionCapability[0] = 0;
    Pre_emptionVulnerability_t preEmptionVulnerability[1];
    preEmptionVulnerability[0] = 0;

    if (buildPDUSessionResourceSetupRequestTransfer(result, transportLayerAddress, gtpTEID, pduSesssionType,
                                                    qosFlowIdentifier, fiveQi, priorityLevelArp, preEmptionCapability,
                                                    preEmptionVulnerability, 1) < 0) {
        fprintf(stderr, "build error");
    }

    for (int i = 0; i < result->size; i++) {
        printf(" %x ", result->buf[i]);
    }
    printf("\n");
    fflush(stdout);

    long amfUeNgapId = 1;
    unsigned long ranUeNgapId = 1;
    long pduSessionId[1];
    pduSessionId[0] = 1;
    const char *pDUSessionNAS_PDU[1];
    pDUSessionNAS_PDU[0] = "123456789";
    int nasLen[1] = {9};
    ngap_NSSAI nssai1 = {.SST = "01", .SSTLen = 2, .SD = "010203", .SDLen = 6};
    ngap_NSSAI snssai[1] = {nssai1};
    const uint8_t *array_transportLayerAddress[1] = {transportLayerAddress};
    const uint8_t *array_gtpTEID[1] = {gtpTEID};
    long array_pduSessionType[1] = {pduSesssionType};
    long *array_qosFlowIdentifier[1] = {qosFlowIdentifier};
    long *array_fiveQI[1] = {fiveQi};
    long *array_priorityLevelArp[1] = {priorityLevelArp};
    long *array_preEmptionCapability[1] = {preEmptionCapability};
    long *array_preEmptionVulnerability[1] = {preEmptionVulnerability};
    int qosFlowSetupRequestLen = 1;
    int array_qosFlowSetupRequestLen[1] = {qosFlowSetupRequestLen};
    NGAP_PDU_t *test;
    test = go_buildPDUSessionResourceSetupRequest(amfUeNgapId, ranUeNgapId, pduSessionId, pDUSessionNAS_PDU, nasLen,
                                                  snssai, array_transportLayerAddress, array_gtpTEID,
                                                  array_pduSessionType, array_qosFlowIdentifier, array_fiveQI,
                                                  array_priorityLevelArp, array_preEmptionCapability,
                                                  array_preEmptionVulnerability, array_qosFlowSetupRequestLen, 1);
    return test;
}


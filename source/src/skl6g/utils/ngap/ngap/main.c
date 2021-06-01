#include <stdio.h>
#include <SliceSupportItem.h>
#include "encode.h"
#include "ngapMsg.h"

int main()
{
    NGAP_PDU_t * test;

    GUAMI_t a1;
    BIT_STRING_t ar1;
    ar1.buf = (uint8_t *) 202;
    ar1.size = 8;
    a1.aMFRegionID = ar1;
    BIT_STRING_t as1;
    as1.buf = (uint8_t *) 1016;
    as1.size = 10;
    a1.aMFSetID = as1;
    BIT_STRING_t ap1;
    ap1.buf = (uint8_t *) 0;
    ap1.size = 6;
    a1.aMFPointer = ap1;

    GUAMI_t a2;
    BIT_STRING_t ar2;
    ar2.buf = (uint8_t *) 202;
    ar2.size = 8;
    a2.aMFRegionID = ar2;
    BIT_STRING_t as2;
    as2.buf = (uint8_t *) 1016;
    as2.size = 10;
    a2.aMFSetID = as2;
    BIT_STRING_t ap2;
    ap2.buf = (uint8_t *) 0;
    ap2.size = 6;
    a2.aMFPointer = ap2;

    const char* ch = "AMF";

    RelativeAMFCapacity_t rac = 255;

    PLMNSupportItem_t plmnSupportItem1;

    OCTET_STRING_t plmnidentity;
    plmnidentity.buf = (uint8_t *) 0x02f839;
    plmnidentity.size = 3;
    plmnSupportItem1.pLMNIdentity = plmnidentity;

    SliceSupportItem_t slicesupportitem1;
    slicesupportitem1.s_NSSAI.sD->buf = (uint8_t *) 0x010203;
    slicesupportitem1.s_NSSAI.sD->size = 3;
    slicesupportitem1.s_NSSAI.sST.buf = (uint8_t *) 0x01;
    slicesupportitem1.s_NSSAI.sST.size = 1;

    SliceSupportList_t * sliceSupportList = (SliceSupportList_t *) calloc(1, sizeof(SliceSupportList_t));
    plmnSupportItem1.sliceSupportList = *sliceSupportList;
    ASN_SEQUENCE_ADD(&plmnSupportItem1.sliceSupportList, &slicesupportitem1);
    PLMNSupportItem_t plmns[1] = {plmnSupportItem1};

    GUAMI_t guamis[2] = {a1, a2};
    test = newNGSetupResponse(guamis, 2, ch, rac, plmns, 1);
    printf("这里是%s!\n", "ngap");
    return 0;
}
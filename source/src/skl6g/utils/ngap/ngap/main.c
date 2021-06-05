#include <stdio.h>
#include <SliceSupportItem.h>
#include "encode.h"
#include "ngapMsg.h"
#include "utils.h"
#include <S-NSSAI.h>
#include <aper_encoder.h>
#include "test.h"

int main()
{

//    testBuildPlmnIdentity();
//    testSetAmfRegionID();
    testSetAmfSetID();



    NGAP_PDU_t * test;

    ServedGUAMIItem_t * servedGuamiItem1 = (ServedGUAMIItem_t *) calloc(1, sizeof(ServedGUAMIItem_t));
    BIT_STRING_t *ar1 = (BIT_STRING_t *)calloc(1, sizeof(BIT_STRING_t));;
    const char * charar1 = "202";
    setBitString(ar1, charar1);
    servedGuamiItem1->gUAMI.aMFRegionID = *ar1;
    BIT_STRING_t *as1 = (BIT_STRING_t *)calloc(1, sizeof(BIT_STRING_t));;
    const char * charas1 = "1016";
    setBitString(as1, charas1);
    servedGuamiItem1->gUAMI.aMFSetID = *as1;
    BIT_STRING_t *ap1 = (BIT_STRING_t *)calloc(1, sizeof(BIT_STRING_t));;
    const char * charap1 = "0";
    setBitString(ap1, charap1);
    servedGuamiItem1->gUAMI.aMFPointer = *ap1;

    ServedGUAMIItem_t * servedGuamiItem2 = (ServedGUAMIItem_t *) calloc(1, sizeof(ServedGUAMIItem_t));
    BIT_STRING_t *ar2 = (BIT_STRING_t *)calloc(1, sizeof(BIT_STRING_t));
    const char * charar2 = "203";
    setBitString(ar2, charar2);
    servedGuamiItem2->gUAMI.aMFRegionID = *ar2;
    BIT_STRING_t *as2 = (BIT_STRING_t *)calloc(1, sizeof(BIT_STRING_t));
    const char * charas2 = "1017";
    setBitString(as2, charas2);
    servedGuamiItem2->gUAMI.aMFSetID = *as2;
    BIT_STRING_t *ap2 = (BIT_STRING_t *)calloc(1, sizeof(BIT_STRING_t));
    const char * charap2 = "1";
    setBitString(ap2, charap2);
    servedGuamiItem2->gUAMI.aMFPointer = *ap2;

    const char* ch = "AMF";

    RelativeAMFCapacity_t rac = 255;

    PLMNSupportItem_t* plmnSupportItem1 = (PLMNSupportItem_t *) calloc(1, sizeof(PLMNSupportItem_t));

    OCTET_STRING_t *plmnidentity = (OCTET_STRING_t *) calloc(1, sizeof(OCTET_STRING_t));
    const char* chplmnidentity = "02f839";
    setOctetString(plmnidentity, chplmnidentity);

    plmnSupportItem1->pLMNIdentity = *plmnidentity;

    SliceSupportItem_t *slicesupportitem1 = (SliceSupportItem_t*) calloc(1, sizeof(SliceSupportItem_t));

    slicesupportitem1->s_NSSAI.sD = (SD_t *) calloc(1, sizeof(SD_t));
    setOctetString(slicesupportitem1->s_NSSAI.sD, "010203");

    setOctetString(&slicesupportitem1->s_NSSAI.sST, "01");


    ASN_SEQUENCE_ADD(&plmnSupportItem1->sliceSupportList.list, slicesupportitem1);
    PLMNSupportItem_t* plmns[1] = {plmnSupportItem1};

    ServedGUAMIItem_t * servedGuamiItem[2] = {servedGuamiItem1, servedGuamiItem2};
    test = newNGSetupResponse(servedGuamiItem, 2, ch, rac, plmns, 1);
    ssize_t  encoded;
    uint8_t * buffer;
    Encode(asn_DEF_NGAP_PDU, test, buffer);
    printf("这里是%s!\n", buffer);
    return 0;
}

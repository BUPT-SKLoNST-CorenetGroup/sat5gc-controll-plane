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
//    testSetAmfSetID();
//    testSetAmfPointer();
//    testSetSst();
    testSetSd();


    NGAP_PDU_t * test;


    const char* ch = "AMF";

    RelativeAMFCapacity_t rac = 255;

//    SliceSupportItem_t *slicesupportitem1 = (SliceSupportItem_t*) calloc(1, sizeof(SliceSupportItem_t));
//
//    slicesupportitem1->s_NSSAI.sD = (SD_t *) calloc(1, sizeof(SD_t));
//    setOctetString(slicesupportitem1->s_NSSAI.sD, "010203");
//
//    setOctetString(&slicesupportitem1->s_NSSAI.sST, "01");
//
//
//    ASN_SEQUENCE_ADD(&plmnSupportItem1->sliceSupportList.list, slicesupportitem1);
//    PLMNSupportItem_t* plmns[1] = {plmnSupportItem1};
//
//    ServedGUAMIItem_t * servedGuamiItem[2] = {servedGuamiItem1, servedGuamiItem2};
//    test = newNGSetupResponse(servedGuamiItem, 2, ch, rac, plmns, 1);
    ssize_t  encoded;
    uint8_t * buffer;
    Encode(asn_DEF_NGAP_PDU, test, buffer);
    printf("这里是%s!\n", buffer);
    return 0;
}

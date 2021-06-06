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
//    testSetSd();
NGAP_PDU_t * test;
    test = test_go_buildNGSetupResponse();

    ssize_t  encoded;
    uint8_t * buffer;
    Encode(asn_DEF_NGAP_PDU, test, buffer);
    printf("这里是%s!\n", buffer);
    return 0;
}

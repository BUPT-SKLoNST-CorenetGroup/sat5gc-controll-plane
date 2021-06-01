#include <stdio.h>
#include "encode.h"
#include "ngapMsg.h"

int main()
{
    NGAP_PDU_t * test;
    test = newNgapMsgPDU(1, ProcedureCode_id_NGSetup, NGSetupResponse, NULL, 0);
    printf("这里是%s!\n", "ngap");
    return 0;
}
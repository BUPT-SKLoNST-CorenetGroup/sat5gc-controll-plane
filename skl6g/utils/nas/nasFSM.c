#include<stdio.h>
#include"nasFSM.h"

void nasMMswitch(enum nasMM_NetworkState state, enum nasMM_NetworkOP operation){
    switch (state)
    {
        case nasMM_DEREGISTERED:{
            if(operation == initialRegistrationSuccess){
                state = nasMM_REGISTERED;
            }

            if(operation == commonProcedureRequest){
                state = nasMM_COMMON_PROCEDURE_INITATED;
            }
            break;
        }

        case nasMM_REGISTERED:{
            if(operation == commonProcedureRequest)
                state = nasMM_COMMON_PROCEDURE_INITATED;

            if(operation == NWinitiatedDeregistrationRequest)
                state = nasMM_DEREGISTERED_INITIATED;

            if(operation == UEinitiatedDeregistrationRequest 
                || operation == NonInitialRegistrationReject 
                || operation == SRreject 
                || operation == implicitDeregistration){
                    
                state = nasMM_DEREGISTERED;
            }

            break;
        }

        case nasMM_COMMON_PROCEDURE_INITATED:{
            if(operation == commonProcedureFail || operation == lowerLayerFail){
                state = nasMM_DEREGISTERED;
            }

            if(operation == commonProcedureSuccess || operation == initialRegistrationSuccess){
                state = nasMM_REGISTERED;
            }

            break;
        }

        case nasMM_DEREGISTERED_INITIATED:{
            if(operation == deregistrationAccept){
                state = nasMM_DEREGISTERED;
            }

            break;
        }

        default: perror("nasFSM: State Error!");break;
    }
}
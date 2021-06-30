#ifndef __NAS_FSM_H__
#define __NAS_FSM_H__

enum nasMM_NetworkState{
    nasMM_DEREGISTERED,
    nasMM_REGISTERED,
    nasMM_COMMON_PROCEDURE_INITATED,
    nasMM_DEREGISTERED_INITIATED
};

enum nasMM_NetworkOP{
    // DEREGISTERED -> REGISTERED
    initialRegistrationSuccess,

    // REGISTERED -> DEREGISTERED
    UEinitiatedDeregistrationRequest,
    NonInitialRegistrationReject,
    SRreject,
    implicitDeregistration,

    // REGISTERED -> COMMON PROCEDURE
    commonProcedureRequest,

    // COMMON PROCEDURE -> REGISTERED
    commonProcedureSuccess,
    // initialRegistrationSuccess,

    // COMMON PROCEDURE -> DEREGISTERED
    commonProcedureFail,
    lowerLayerFail,

    // DEREGISTERED -> COMMON PROCEDURE
    // commonProcedureRequest, repeated

    // REGISTERED -> DEREGISTERED INITIATED
    NWinitiatedDeregistrationRequest,

    // DEREGISTERED INITIATED -> DEREGISTERED
    deregistrationAccept
};

void nasMMswitch(enum nasMM_NetworkState state, enum nasMM_NetworkOP operation);

#endif
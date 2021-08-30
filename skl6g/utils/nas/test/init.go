package main

import (
	"github.com/looplab/fsm"
	models "source/skl6g/nf_services/amf/models"
)
var NasFSM *fsm.FSM
var NasM *NasMessage
func Init(){
	initFsm()
	initData()
	NasFSM.Event("CommonProcedureReq","123","1`23123412412")
}
func initFsm(){
	NasFSM = fsm.NewFSM(
		"Deregistered",
		fsm.Events{
			{Name: "InitRegistrationSuccess", Src: []string{"Deregistered", "CommonProcedureInitiated"}, Dst: "Registered"},
			{Name: "CommonProcedureReq", Src: []string{"Deregistered", "Registered"}, Dst: "CommonProcedureInitiated"},
			{Name: "CommonProcedureFail", Src: []string{"CommonProcedureInitiated"}, Dst: "Deregistered"},
			{Name: "LowerLayerFail", Src: []string{"CommonProcedureInitiated"}, Dst: "Deregistered"},
			{Name: "CommonProcedureSuccess", Src: []string{"CommonProcedureInitiated"}, Dst: "Registered"},
			{Name: "NWInitalDeregistrationReq", Src: []string{"Registered"}, Dst: "DeregisteredInitiated"},
			{Name: "DeregistrationAccept", Src: []string{"DeregisteredInitiated"}, Dst: "Deregistered"},
			{Name: "UEInitalDeregistrationReq", Src: []string{"Registered"}, Dst: "Deregistered"},
			{Name: "NonInitialRegistrationReject", Src: []string{"Registered"}, Dst: "Deregistered"},
			{Name: "SRReject", Src: []string{"Registered"}, Dst: "Deregistered"},
			{Name: "ImplicitDeregistration", Src: []string{"Registered"}, Dst: "Deregistered"},
			{Name: "StartAuth", Src: []string{"Deregistered"}, Dst: "CommonProcedureInitiated"},
			{Name: "AuthSuccess", Src: []string{"CommonProcedureInitiated"}, Dst: "CommonProcedureInitiated"},
			{Name: "StartSecurityMode", Src: []string{"CommonProcedureInitiated"}, Dst: "CommonProcedureInitiated"},
			{Name: "SecurityModeSuccess", Src: []string{"CommonProcedureInitiated"}, Dst: "CommonProcedureInitiated"},
		},
		fsm.Callbacks{
			"before_StartAuth":         beforeStartAuth,
			"StartAuth":                startAuth,
			"AuthSuccess":              AuthSuccess,
			"before_StartSecurityMode": beforeStartSecurityMode,
			"StartSecurityMode":        startSecurityMode,
			"SecurityModeSuccess":      securityModeSuccess,
			"InitRegistrationSuccess":  initRegistrationSuccess,

			"CommonProcedureReq":           commonProcedureReq,
			"CommonProcedureFail":          commonProcedureFail,
			"LowerLayerFail":               lowerLayerFail,
			"CommonProcedureSuccess":       commonProcedureSuccess,
			"NWInitalDeregistrationReq":    nwInitalDeregistrationReq,
			"DeregistrationAccept":         deregistrationAccept,
			"UEInitalDeregistrationReq":    ueInitalDeregistrationReq,
			"NonInitialRegistrationReject": nonInitialRegistrationReject,
			"SRReject":                     srReject,
			"ImplicitDeregistration":       ImplicitDeregistration,
		})
}
func initData(){
	NasM = &NasMessage{models.NasMessage{
		Snssai:[]models.Snssai{
			{1,"66051"},
		},
		Dnn: "internet",
		PduSessionId:1,
		PduSessionType: models.Initial_Request,
	},

	}
}
func beforeStartAuth(event *fsm.Event) {

}

func startAuth(event *fsm.Event) {

}

func beforeStartSecurityMode(event *fsm.Event) {

}

func startSecurityMode(event *fsm.Event) {

}

func securityModeSuccess(event *fsm.Event) {

}

func AuthSuccess(event *fsm.Event) {

}

func initRegistrationSuccess(event *fsm.Event) {

}

func lowerLayerFail(event *fsm.Event) {

}

func nwInitalDeregistrationReq(event *fsm.Event) {

}

func deregistrationAccept(event *fsm.Event) {

}

func ueInitalDeregistrationReq(event *fsm.Event) {

}

func nonInitialRegistrationReject(event *fsm.Event) {

}

func srReject(event *fsm.Event) {

}

func ImplicitDeregistration(event *fsm.Event) {

}
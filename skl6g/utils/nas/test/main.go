package main

import "C"
import (
	"fmt"
	"github.com/labstack/echo"
	"source/skl6g/nf_services/amf/models"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas"
	"source/skl6g/utils/nas/message"
	"strconv"
	"unsafe"
)

//这里的Common Procedure是排除了Auth和SecurityMode的，特指Registered之后的CommonProcedure
func transfer(str string) []byte {
	result := []byte{}
	for i := 0; i < len(str); i += 2 {
		var x, y uint8
		if str[i] >= '0' && str[i] <= '9' {
			x = str[i] - '0'
		} else if str[i] >= 'a' && str[i] <= 'f' {
			x = str[i] - 'a' + 10
		}
		if str[i+1] >= '0' && str[i+1] <= '9' {
			y = str[i+1] - '0'
		} else if str[i+1] >= 'a' && str[i+1] <= 'f' {
			y = str[i+1] - 'a' + 10
		}
		result = append(result, x<<4|y)
	}
	return result
}
func testGetNasMessage(ue *models.AMFUe) {
	ue.NASFSM.SetState("CommonProcedureInitiated")
	if ue.NASFSM == nil {
		fmt.Println("ue.NASFSM is nil")
		return
	}
	fmt.Println(ue.NASFSM.Current())
	//str1 := "7e02bf790734027e00670100152e0101c1ffff91a12801007b000780000a00000d00120181220401010203250908696e7465726e6574" //ULNASTransport
	//str1 :=  "7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100" //registration request
	str1 := "7e00572d1024d63ca4b368300f8f731601042cb439" // authentication response
	str := transfer(str1)
	x := C.long(1)
	nas.HandleNAS(ue, unsafe.Pointer(&x), str)
}
func testSendNasMessage(ue *models.AMFUe) {
	//message.SendDLNasTransport(ue, utils.PDUSessionEstablishmentAccept, 1)
	testByte, len, _ := message.BuildSecurityModeCommand(ue, models.G3PP_ACCESS)
	fmt.Printf(string(testByte))
	fmt.Printf("length is " + strconv.Itoa(len))
}
func main() {
	e := echo.New()
	handler2.Init(e.Group(""), "8081")
	handler2.AMFContext.AllowedNssai[0].Sd = "010203"
	handler2.AMFContext.AllowedNssai[0].Sst = 1
	ue := models.AMFUe{
		SmContextList: make(map[int32]*models.SmContext),
		AccessType:    map[models.AccessType]bool{models.G3PP_ACCESS: true, models.NON_3_GPP_ACCESS: false},
		AllowedNssai: models.AllowedNssai{
			AllowedSnssaiList: make([]models.AllowedSnssai, 0),
			AccessType:        models.G3PP_ACCESS,
		},
		Guti: models.G5_GUTI{
			PlmnId: models.PlmnId{
				Mnc: "93",
				Mcc: "208",
			},
			AmfId: models.AmfId{
				AmfSetId:    "1016",
				AmfPointer:  "0",
				AmfRegionId: "202",
			},
			Tmsi: "1",
		},
		T3512Value:               60,
		T3502Value:               60,
		UeContextRequest:         true,
		Pei:                      "imeisv-4370816125ffff51",
		Suci:                     "suci-0-274-012-0001-0-01-00012080f6",
		SecurityContextAvailable: true,
		NgKsi: models.NgKsi{
			Tsc: "0",
			Ksi: 0x07,
		},
		MacFailed: true,
	}
	nas.InitUEFSM(&ue)
	//testGetNasMessage(&ue)
	testSendNasMessage(&ue)
}

package nas

/*
#cgo LDFLAGS: -lnas
#include "nasMessage.h"
#include "nasDecode.h"

void genEncodeBuffer(struct EncodeBuffer *encodeBuffer, char * pdu, int len) {
	 if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }
	for(int i = 0; i < len; i++) {
		encodeBuffer->buffer[i] = *pdu;
		pdu++;
	}
	encodeBuffer->len = len;
}

*/
import "C"
import (
	"encoding/hex"
	"errors"
	"fmt"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/handler"
	"strconv"
	"unsafe"
)
import "source/skl6g/utils/nas/utils"

//todo: 参数可以再斟酌一下
func HandleNAS(ue *models.AMFUe, procedureCode unsafe.Pointer, NASPDU []byte) {
	//解码，C.truct_DecodeStruct
	if ue == nil {
		AMFHandler.Logger.Error("[NAS]RanUe is nil")
		return
	}

	if NASPDU == nil {
		AMFHandler.Logger.Error("[NAS]NAS PDU is nil")
		return
	}
	//todo: 这里是随便写的，到时候还是要具体修改
	var encodeBuffer *C.struct_EncodeBuffer
	encodeBuffer = (*C.struct_EncodeBuffer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_EncodeBuffer)))

	//arr := [65535]C.char{}
	//for i:=0;i < len(NASPDU) && i < 65535;i++{
	//	arr[i] = C.char(NASPDU[i])
	//}
	////encodeBuffer.buffer = (*C.char)(C.CBytes(NASPDU))
	//encodeBuffer.buffer = arr
	//encodeBuffer.loc = &arr[0]
	//encodeBuffer.len = C.uint32_t(len(NASPDU))

	C.genEncodeBuffer(encodeBuffer, (*C.char)(C.CBytes(NASPDU)), (C.int)(len(NASPDU)))

	var decodeStruct *C.struct_DecodeStruct
	decodeStruct = (*C.struct_DecodeStruct)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_DecodeStruct)))

	fmt.Println("NAS BYTE PDU = " + hex.EncodeToString(NASPDU))
	fmt.Println("encodeBuffer.len = " + strconv.Itoa(int(encodeBuffer.len)))

	C.nasMessageDecode(encodeBuffer, decodeStruct)

	var accessType string
	if ue.AccessType["3GPP_ACCESS"] {
		accessType = "3GPP_ACCESS"
	} else {
		accessType = "NON_3GPP_ACCESS"
	}
	if err := Dispatch(ue, models.AccessType(accessType), procedureCode, unsafe.Pointer(decodeStruct)); err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
	}
}

//todo: 参数可以再斟酌一下
func Dispatch(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) error {
	//在dispatch里面根据不同的gmm.messageType选择对应的handler
	plainMsg1 := (*C.struct_DecodeStruct)(plainMsg)
	msgType := utils.MessageType(plainMsg1.messageType)

	//todo 根据ue的状态调用对应的handler，如果ue在错误的状态遇到了错误的报文，那么要报错
	// 在ueNAS状态机中设置一个新的event——RecivedGMMMsg，在这个函数中进行判断当前ue的状态是否正确并根据msg type执行不同操作。
	switch msgType {
	case utils.RegistrationRequest:
		if err := handler.HandleRegistrationRequest(ue, accessType, procedureCode, plainMsg); err != nil {
			return err
		}
	case utils.AuthenticationResponse:
		handler.HandleAuthenticationResponse(ue, accessType, procedureCode, plainMsg)
	case utils.SecurityModeCommand:
		if err := handler.HandleSecurityModeComplete(ue, accessType, procedureCode, plainMsg); err != nil {
			return err
		}
	case utils.ULNASTransport:
		handler.HandleULNASTransport(ue, accessType, procedureCode, plainMsg)
	case utils.RegistrationComplete:
		handler.HandleRegistrationComplete(ue, accessType, procedureCode, plainMsg)
	case utils.PDUSessionEstablishmentRequest:
		handler.HandlePDUSessionEstablishmentRequest(ue, accessType, procedureCode, plainMsg)
	default:
		AMFHandler.Logger.Error("[NAS]Unsupported message type")
		return errors.New("Unsupported message type")
	}
	return nil
}

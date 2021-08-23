package nas

import "C"
import "source/skl6g/nf_services/amf/models"

//TO-DO: 参数可以再斟酌一下
func handleNAS(ue *models.AMFUe, procedureCode C.long, NASPDU []byte) {
	//解码，C.truct_DecodeStruct
}

//TO-DO: 参数可以再斟酌一下
func Dispatch(ue *models.AMFUe, accessType models.AccessType, procedureCode C.long, plainMsg C.struct_DecodeStruct) {
	//在dispatch里面根据不同的gmm.messageType选择对应的handler

}

package handler
import "C"
import "source/skl6g/nf_services/amf/models"

func HandleRegistrationComplete(ue *models.AMFUe, accessType models.AccessType, procedureCode C.long, plainMsg C.struct_DecodeStruct) {

	//todo 停止timer 3550
}

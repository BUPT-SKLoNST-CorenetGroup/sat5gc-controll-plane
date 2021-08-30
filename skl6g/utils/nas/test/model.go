package main
import (
	models "source/skl6g/nf_services/amf/models"
	"source/skl6g/utils/nas/utils"
)
type NasMessage struct {
	models.NasMessage
	payloadContainerType utils.PayloadContainer
	oldPduSessionIdExist bool
	requestTypeExist bool
	requestType utils.RequestType
}
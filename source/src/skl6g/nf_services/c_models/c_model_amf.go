package c_models
import "../amf/models"
type AMF struct {
	ListOfG3PPUe map[string]*models.UeContext
	ListOfNon3GPPUe map[string]*models.UeContext
	AmfId AmfId
}
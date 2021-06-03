package c_models
import "../amf/models"
type RegistrationRequest struct {
	//must
	RegistrationType RegistrationType `json:"registrationType"`
	G5_GUTI G5_GUTI `json:"g5_GUTI"`
	SecurityParameters string `json:"securityParameters,omitempty"`
	Pei string `json:"pei,omitempty"`
	//optional
	NssaiMappingList []NssaiMapping `json:"nssaiMappingList,omitempty"`
	Supi string `json:"supi,omitempty"`
	// customized
	UseG5_GUTI bool `json:"useG5_GUTI"`
	AccessType models.AccessType `json:"accessType"`
}
package models
type SmContext struct{
	PduSessionID int32
	Snssai       Snssai
	Dnn          string
	AccessType   AccessType
	//PlmnID       PlmnId

	// SMF information
	SmfID  string
	SmfUri string
}
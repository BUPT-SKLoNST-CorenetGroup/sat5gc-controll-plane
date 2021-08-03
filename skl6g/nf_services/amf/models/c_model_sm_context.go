package models

// SMF information
type SmContext struct {
	SmfID             string
	SmfUri            string
	UserLocation      UserLocation
	PduSessionContext *PduSessionContext
}

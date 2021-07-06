package models

//UEcontext
type AMFUe struct {
	/* Ue Identity*/
	PlmnId              PlmnId
	Suci                Suci
	Supi                Supi
	UnauthenticatedSupi bool
	Gpsi                string
	Pei                 string
	Tmsi                G5_S_Tmsi // 5G-Tmsi
	Guti                G5_GUTI

	RanUeNgapId int64
	AmfUeNgapId int64

	Location UserLocation

	ServingAmfChanged bool

	RegistrationRequest *UeContextTransferReqData
	AccessType          map[AccessType]bool
	/* Pdu Sesseion */
	SmContextList map[int32]*SmContext

	AMFRan *AMFRan
}

package models

//UEcontext
type AMFUe struct {
	/* Ue Identity*/
	PlmnId              PlmnId
	Suci                string
	Supi                string
	UnauthenticatedSupi bool
	Gpsi                string
	Pei                 string
	Tmsi                G5_S_Tmsi // 5G-Tmsi
	Guti                G5_GUTI

	RanUeNgapId int64
	AmfUeNgapId int64

	Location UserLocation

	UeContextRequest     bool
	RRCEstalishmentCause string

	ServingAmfChanged bool

	UeContextTransferReqData *UeContextTransferReqData
	AccessType               map[AccessType]bool
	/* Pdu Sesseion */
	SmContextList map[int32]*SmContext

	AMFRan *AMFRan

	SeafData SeafData
}

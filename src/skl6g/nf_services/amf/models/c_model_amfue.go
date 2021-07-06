package models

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

	ServingAmfChanged bool

	RegistrationRequest *UeContextTransferReqData
	AccessType map[AccessType]bool
	/* Pdu Sesseion */
	SmContextList   map[int32]*SmContext
}
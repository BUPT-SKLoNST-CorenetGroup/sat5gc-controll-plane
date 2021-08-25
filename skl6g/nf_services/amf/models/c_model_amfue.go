package models
import "C"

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

	/*UE Registration*/
	// RegistrationRequest C.struct_ParamRegistrationRequest //根据TS 24 501, 需要将Registration Request整个消息存入uecontext中。
	FiveGSRegistrationType uint8 //5GS注册类型
	NgKsi NgKsi



	UeContextTransferReqData *UeContextTransferReqData
	AccessType               map[AccessType]bool
	/* Pdu Sesseion */
	SmContextList map[int32]*SmContext

	AMFRan *AMFRan

	SeafData SeafData
}

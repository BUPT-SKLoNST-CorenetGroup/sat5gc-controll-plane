package models

type AMFContext struct{
	Ue map[string] *AMFUe
	NfId string
	Name string
	PlmnSupportList []PlmnSupportItem
}
package c_models

type AnParameters struct{
	Tmsi string `json:"tmsi"`
	PlmnId PlmnId `json:"plmnId"`
	Snssai Snssai `json:"snssai"`
	EstablishmentCause EstablishmentCause `json:"establishmentCause,omitempty"`
	IABIndication string `json:"iABIndication,omitempty"`
}
package handler

import (
	"math/rand"
	models2 "source/skl6g/nf_services/amf/models"
)

const (
	MAX_INT32 int32 = 2147483647
)

type Ue struct {
	G5GUTI     string
	AccessType models2.AccessType
}

var UeInfo = Ue{}

//随机生成5G-GUTI
func Generate5G_GUTI() {

}

//随机生成PDU-session-id
func GeneratePduSessionId() int32 {
	return rand.Int31n(MAX_INT32)
}

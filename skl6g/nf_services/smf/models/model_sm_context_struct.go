package models

//维护smf的数据结构
//created by zyy
type SmContextStruct struct {
	SmContextId  map[string]*SmContext
	PduSessionId map[int32]string
}

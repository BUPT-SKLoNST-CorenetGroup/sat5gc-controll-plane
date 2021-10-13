package handler

import (
	models2 "source/skl6g/nf_services/amf/models"
)

//来源:TS29518 5.2.2.2.1.1 2a
//功能:完整性检测
//NAS层——不予执行
func IntegrityCheck(ueContextTransferReqData *models2.UeContextTransferReqData) error { return nil }

//TS29518 5.2.2.2.1.1 2a
//判断N2接口能否重定位到new amf
func NonN2Relocation(ueContextTransferReqData *models2.UeContextTransferReqData) bool {
	//判断old amf与new amf的接入方式不同 && old amf判断N2接口不能重定位到new amf，return true
	return true
}

//TS29518 5.2.2.2.1.1 2a 根据ueContextId得到对应的UEContext
//ueContextId可能为5G-GUTI或SUPI
//func GetUEContext(ueContextId string)(models.UeContext,error){
//	return models.UeContext{},nil
//}

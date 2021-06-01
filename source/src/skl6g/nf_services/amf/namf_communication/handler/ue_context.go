package handler

import "../../models"

//来源:TS29518 5.2.2.2.1.1 2a
//功能:完整性检测
//NAS层——不予执行
func IntegrityCheck(ueContextTransferReqData *models.UeContextTransferReqData)error{return nil}

//来源:TS29518 5.2.2.2.1.1 2a
//功能:判断N2接口能否重定位到new amf
func N2Relocation(Plmnid models.PlmnId)bool{
	//old amf判断N2接口不能重定位到new amf，return true
	return true
}

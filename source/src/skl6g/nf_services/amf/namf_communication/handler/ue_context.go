package handler
/*
*用于ue_context的函数
*/
import "../../models"

//来源:TS29518 5.2.2.2.1.1 2a
//功能:完整性检测
//NAS层——不予执行
func IntegrityCheck(ueContextTransferReqData *models.UeContextTransferReqData)error{return nil}

//来源:TS29518 5.2.2.2.1.1 2a
//功能:判断N2接口能否重定位到new amf
func N2Relocation(Plmnid models.PlmnId)bool{
	//old amf判断N2接口不能重定位到new amf，return true
	//中国移动的MCC为460，MNC可为00,02,04,07,08
	//这里定义如果plmnid不是中国移动，则判定无法重定位
	chinaMobileMNC := []string{"00","02","04","07","08"}
	chinaMCC := "460"
	plmnid := Plmnid.Mcc+Plmnid.Mnc
	for _,MNC := range chinaMobileMNC{
		if plmnid == chinaMCC + MNC{
			return true
		}
	}
	return false
}

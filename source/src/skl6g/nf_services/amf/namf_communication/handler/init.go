package handler

import (
	"github.com/labstack/echo"
	"../../models"
)
/*
*用于AMF的初始化处理
*1.初始化AMF数据结构
*/
var AMF models.AMFInfo
//customized
//功能:初始化
func Init(c *echo.Group){
	InitAMF()
	NewRouter(c)
}
//customized
//功能:初始化AMF
func InitAMF(){
	AMF.ListOfG3PPUe = make(map[string] *models.UeContext)
	AMF.ListOfNon3GPPUe = make(map[string] *models.UeContext)
	AMF.AmfId = models.AmfId{
		AmfRegionId:"000",
		AmfSetId: "00",
		AmfPointer: "0",
	}
	AMF.ListOfUeContextTransferReqData = make(map[string] *models.UeContextTransferReqData)
	AMF.ListOfPDUSessionUE = make(map[int32]string)
	AMF.ListOfPduSessionContext = make(map[int32] *models.PduSessionContext)
}
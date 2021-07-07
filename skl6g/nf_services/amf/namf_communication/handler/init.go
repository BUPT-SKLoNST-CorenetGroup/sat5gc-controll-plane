package handler

import (
	"../../../../../../vendor/github.com/labstack/echo"
	"../../../../config"
	"../../models"
	"fmt"
	"math/rand"
)
/**
* AMF
*	用于AMF的初始化处理
*	1.初始化AMF数据结构和一些全局变量
*	2.注册路由
*	3.如果是Old AMF,则初始化一个用于测试的UEContext
*/
var AMF models.AMFInfo
var ChinaMobileMNC = []string{"00","02","04","07","08"}//中国移动的MNC

//customized
//功能:初始化AMF相关数据结构和功能
func Init(c *echo.Group,port string){
	initAMF()
	NewRouter(c)
	initUeContext(port)
}

//customized
//功能:初始化AMF
func initAMF(){
	AMF.ListOfG3PPUe = make(map[string] *models.UeContext)
	AMF.ListOfNon3GPPUe = make(map[string] *models.UeContext)
	AMF.AmfId = models.AmfId{
		AmfRegionId:"000",
		AmfSetId: "00",
		AmfPointer: "0",
	}
	AMF.PlmnId = GenerateRandomPlmnId()
	AMF.ListOfUeContextTransferReqData = make(map[string] *models.UeContextTransferReqData)
	AMF.ListOfPduSessionUE = make(map[int32]string)
	AMF.ListOfPduSessionContext = make(map[int32] *models.PduSessionContext)
	AMF.ListOfPduSessionSnssai = make(map[int32] *models.Snssai)
	AMF.ListOfSmfId = make(map[int32]string)
	AMF.ListOfPduAccessType = make(map[int32]models.AccessType)
	AMF.AllowedNssai = make([]models.Snssai,1)
	fmt.Println("AMF info:",AMF)
}

//customized
//功能:初始化一个UeContext
func initUeContext(port string){
	//对应Old AMF的port,生成一个测试用的UEContext
	supi := models.Supi{
		PlmnId: models.PlmnId{
			Mcc: "460",
			Mnc: "00",
		},
		Msin: "1357924680",
	}
	g5GUTI := models.G5_GUTI{
		PlmnId: models.PlmnId{
			Mcc: "460",//中国
			Mnc: "00",//中国移动
		},
		AmfId: models.AmfId{
			AmfRegionId: "00",
			AmfSetId: "000",
			AmfPointer: "0",
		},
		Tmsi: "00000000",
	}
	ueContext := models.UeContext{
		Supi:TransferSupi(supi),
		SupiUnauthInd:false,//supi已授权
		Pei: config.Pei,
	}
	if port == config.OldAmf{
		AMF.ListOfG3PPUe[TransferG5_GUTI(g5GUTI)] = &ueContext
		fmt.Print("Init ueContext succeed\n")
	}
}

//customized
//功能:随机生成一个中国移动的Plmn id
func GenerateRandomPlmnId()models.PlmnId{
	var plmnid models.PlmnId
	plmnid.Mcc = "460"//代表中国
	plmnid.Mnc = ChinaMobileMNC[rand.Intn(len(ChinaMobileMNC))]
	return plmnid
}
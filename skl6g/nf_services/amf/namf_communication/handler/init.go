package handler

/***************************
**           概要          **
**      初始化AMF相关参数    **
****************************/

/*************************************************
**           			功能				        **
**  1.初始化AMF数据结构和一些全局变量				    **
**  2.注册路由									**
**  3.如果是Old AMFContext,则初始化一个用于测试的UEContext   **
**  4.初始化logger								**
*************************************************/
import (
	"errors"
	"github.com/issue9/autoinc"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"math/rand"
	"net"
	"os"
	config2 "source/skl6g/config"
	"source/skl6g/nf_services/amf/models"
	models2 "source/skl6g/nf_services/smf/models"
	"strconv"
)

var AMFContext models.AMFContext
var ChinaMCC = "460"                                        //中国的MNC
var ChinaMobileMNC = []string{"00", "02", "04", "07", "08"} //中国移动的MNC
var Logger *zap.Logger
var FilePath = "../../../log/" //Log文件路径
var AMFUENGAPIDGenerator = autoinc.New(1, 1, 1)
var TMSIGenerator = autoinc.New(1, 1, 1)

//Init customized
//功能:初始化AMF相关数据结构和功能
func Init(e *echo.Group, port string) {
	var fileName string
	if port == config2.NewAmf {
		fileName = "new_amf.log"
	} else {
		fileName = "old_amf.log"
	}
	Logger = initLogger(fileName)
	initAMF()
	NewRouter(e)
	initUeContext(port)
}

//customized
//功能:得到logger的编码器
func getEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	return zapcore.NewJSONEncoder(encoderConfig)
}

//customized
//功能:初始化logger
func initLogger(fileName string) *zap.Logger {
	encoder := getEncoder()
	//file, _ := os.Create(FilePath + fileName)
	file, _ := os.Create(fileName)
	writeSyncer := zapcore.AddSync(file)
	core := zapcore.NewCore(encoder, writeSyncer, zapcore.DebugLevel)
	logger := zap.New(core, zap.AddCaller())
	//sugarLogger := logger.Sugar()
	return logger
}

//customized
//功能:初始化AMF
func initAMF() {
	AMFContext.Ue = make(map[string]*models.AMFUe)
	AMFContext.Ran = make(map[net.Conn]*models.AMFRan)

	AMFContext.Name = "BuptAmf"
	initPlmnSupportList()
	initServedGUAMIList()
	AMFContext.RelativeCapacity = 0xff

	AMFContext.AmfId = models.AmfId{
		AmfRegionId: "202",
		AmfSetId:    "1016",
		AmfPointer:  "0",
	}
	AMFContext.PlmnId = generateRandomPlmnId()
	AMFContext.AllowedNssai = make([]models.Snssai, 1)

	Logger.Info("[AMFContext]Initialization")
}

//customized
//功能:初始化AMFContext的PlmnSupportList
func initPlmnSupportList() {
	AMFContext.PlmnSupportList = make([]models.PlmnSupportItem, 0, models.MaxNumOfPLMNs)
	//参考free5gc
	snssai := []models.Snssai{
		{
			Sst: 01,
			Sd:  "010203",
		},
		{
			Sst: 01,
			Sd:  "112233",
		},
	}
	plmnSupportItem := models.PlmnSupportItem{
		PlmnId: models.PlmnId{
			Mcc: "208",
			Mnc: "93",
		},
		SNssaiList: snssai,
	}
	AMFContext.PlmnSupportList = append(AMFContext.PlmnSupportList, plmnSupportItem)
	for i := 0; i < len(ChinaMobileMNC); i++ {
		plmnSupportItem := models.PlmnSupportItem{
			PlmnId: models.PlmnId{
				Mcc: ChinaMCC,
				Mnc: ChinaMobileMNC[i],
			},
			SNssaiList: snssai,
		}
		AMFContext.PlmnSupportList = append(AMFContext.PlmnSupportList, plmnSupportItem)
	}
}

//customized
//功能:初始化ServedGUAMIList
func initServedGUAMIList() {
	AMFContext.ServedGUAMIList = make([]models.Guami, 0, models.MaxNumOfServedGuamiList)
	guami := models.Guami{
		PlmnId: models.PlmnIdNid{
			Mcc: "208",
			Mnc: "93",
		},
		AmfId: TransferAMFId(AMFContext.AmfId),
	}
	AMFContext.ServedGUAMIList = append(AMFContext.ServedGUAMIList, guami)
	for i := 0; i < len(ChinaMobileMNC); i++ {
		guami := models.Guami{
			PlmnId: models.PlmnIdNid{
				Mcc: ChinaMCC,
				Mnc: ChinaMobileMNC[i],
			},
			AmfId: TransferAMFId(AMFContext.AmfId),
		}
		AMFContext.ServedGUAMIList = append(AMFContext.ServedGUAMIList, guami)
	}
}

//customized
//功能:初始化一个UeContext
func initUeContext(port string) {
	//plmn Id
	plmnId := models.PlmnId{
		Mcc: "460", //中国
		Mnc: "00",  //中国移动
	}
	//对应Old AMF的port,生成一个测试用的UEContext
	supi := models.Supi{
		PlmnId: plmnId,
		Msin:   "1357924680",
	}
	g5GUTI := models.G5_GUTI{
		PlmnId: plmnId,
		AmfId: models.AmfId{
			AmfRegionId: AMFContext.AmfId.AmfRegionId,
			AmfSetId:    AMFContext.AmfId.AmfSetId,
			AmfPointer:  AMFContext.AmfId.AmfPointer,
		},
		Tmsi: "00000000",
	}
	tmsi := models.G5_S_Tmsi{
		AmfSetId:   AMFContext.AmfId.AmfSetId,
		AmfPointer: AMFContext.AmfId.AmfPointer,
		Tmsi:       "00000000",
	}
	ueContext := models.AMFUe{
		NASFSM: nil,

		PlmnId:              generateRandomPlmnId(),
		Supi:                TransferSupi(supi),
		Suci:                "",
		UnauthenticatedSupi: false,
		Gpsi:                "",
		Pei:                 config2.Pei,
		Tmsi:                tmsi,
		Guti:                g5GUTI,

		RanUeNgapId: 1, //参考free5gc
		AmfUeNgapId: 1, //参考free5gc

		Location:         models.UserLocation{},
		RegistrationArea: make([]models2.Tai, 0),

		UeContextRequest:     false,
		RRCEstalishmentCause: "",

		ServingAmfChanged:        false,
		UeContextTransferReqData: nil,

		AccessType:    map[models.AccessType]bool{models.G3PP_ACCESS: true, models.NON_3_GPP_ACCESS: false},
		SmContextList: make(map[int32]*models.SmContext),
		AMFRan:        nil,
		SeafData:      models.SeafData{},
	}
	if port == config2.OldAmf {
		AMFContext.Ue[TransferG5_GUTI(g5GUTI)] = &ueContext
	}
}

//customized
//功能:随机生成一个中国移动的Plmn id
func generateRandomPlmnId() models.PlmnId {
	var plmnid models.PlmnId
	plmnid.Mcc = "460" //代表中国
	plmnid.Mnc = ChinaMobileMNC[rand.Intn(len(ChinaMobileMNC))]
	return plmnid
}

//功能: 根据ranuenagapid在对应的RAN中查找ranUE
func RANUEFindbyRANUENGAPID(ran *models.AMFRan, ranUENGAPID int64) *models.AMFUe {
	ue, ok := ran.RANUe[ranUENGAPID]
	if ok {
		return ue
	} else {
		return nil
	}

}

//功能：在对应的ran中建立一个新的ranue并进行对应的初始化
func NewRANUE(ran *models.AMFRan, ranuengapid int64) (*models.AMFUe, error) {
	ranUE := models.AMFUe{
		AccessType: map[models.AccessType]bool{models.G3PP_ACCESS: true, models.NON_3_GPP_ACCESS: false}, //默认方式都是3gpp access
	}

	amfuengapid, ok := AMFUENGAPIDGenerator.ID()
	if ok == false {
		Logger.Error("[NGAP]Allocate AMF UE NGAP ID error")
		return nil, errors.New("Allocate AMF UE NGAP ID error")
	}
	ranUE.RanUeNgapId = ranuengapid
	ranUE.AmfUeNgapId = amfuengapid
	ranUE.AMFRan = ran
	ran.RANUe[ranuengapid] = &ranUE //这里函数返回后会不会自动释放ranUE呢？

	//set ue.GUTI
	ranUE.Guti.AmfId.AmfSetId = AMFContext.AmfId.AmfSetId
	ranUE.Guti.AmfId.AmfPointer = AMFContext.AmfId.AmfPointer
	ranUE.Guti.AmfId.AmfRegionId = AMFContext.AmfId.AmfRegionId
	//暂时定死吧
	ranUE.Guti.PlmnId.Mcc = "208"
	ranUE.Guti.PlmnId.Mnc = "93"
	//ranUE.Guti.PlmnId.Mnc = AMFContext.ServedGUAMIList[0].PlmnId.Mnc
	//ranUE.Guti.PlmnId.Mcc = AMFContext.ServedGUAMIList[0].PlmnId.Mcc
	ranUE.SmContextList = make(map[int32]*models.SmContext)
	tmsi, ok := TMSIGenerator.ID()
	if ok == false {
		Logger.Error("[NGAP]Allocate AMF UE NGAP ID error")
		return nil, errors.New("Allocate AMF UE NGAP ID error")
	}
	ranUE.Guti.Tmsi = strconv.FormatInt(tmsi, 10)

	return &ranUE, nil
}

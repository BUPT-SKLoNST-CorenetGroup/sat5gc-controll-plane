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
	models2 "source/skl6g/nf_services/amf/models"
	"source/skl6g/utils/nas"
)

var AMFContext models2.AMFContext
var ChinaMCC = "460"                                        //中国的MNC
var ChinaMobileMNC = []string{"00", "02", "04", "07", "08"} //中国移动的MNC
var Logger *zap.Logger
var FilePath = "../log/" //Log文件路径
var AMFUENGAPIDGenerator = autoinc.New(0, 1, 1)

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
	file, _ := os.Create(FilePath + fileName)
	writeSyncer := zapcore.AddSync(file)
	core := zapcore.NewCore(encoder, writeSyncer, zapcore.DebugLevel)
	logger := zap.New(core, zap.AddCaller())
	//sugarLogger := logger.Sugar()
	return logger
}

//customized
//功能:初始化AMF
func initAMF() {
	AMFContext.Ue = make(map[string]*models2.AMFUe)
	AMFContext.Ran = make(map[net.Conn]*models2.AMFRan)

	AMFContext.Name = "BuptAmf"
	initPlmnSupportList()
	initServedGUAMIList()
	AMFContext.RelativeCapacity = 0xff

	AMFContext.AmfId = models2.AmfId{
		AmfRegionId: "202",
		AmfSetId:    "1016",
		AmfPointer:  "0",
	}
	AMFContext.PlmnId = generateRandomPlmnId()
	AMFContext.AllowedNssai = make([]models2.Snssai, 1)

	Logger.Info("[AMFContext]Initialization")
}

//customized
//功能:初始化AMFContext的PlmnSupportList
func initPlmnSupportList() {
	AMFContext.PlmnSupportList = make([]models2.PlmnSupportItem, 0, models2.MaxNumOfPLMNs)
	//参考free5gc
	snssai := []models2.Snssai{
		{
			Sst: 01,
			Sd:  "010203",
		},
		{
			Sst: 01,
			Sd:  "112233",
		},
	}
	plmnSupportItem := models2.PlmnSupportItem{
		PlmnId: models2.PlmnId{
			Mcc: "208",
			Mnc: "93",
		},
		SNssaiList: snssai,
	}
	AMFContext.PlmnSupportList = append(AMFContext.PlmnSupportList, plmnSupportItem)
	for i := 0; i < len(ChinaMobileMNC); i++ {
		plmnSupportItem := models2.PlmnSupportItem{
			PlmnId: models2.PlmnId{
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
	AMFContext.ServedGUAMIList = make([]models2.Guami, 0, models2.MaxNumOfServedGuamiList)
	guami := models2.Guami{
		PlmnId: models2.PlmnIdNid{
			Mcc: "208",
			Mnc: "93",
		},
		AmfId: TransferAMFId(AMFContext.AmfId),
	}
	AMFContext.ServedGUAMIList = append(AMFContext.ServedGUAMIList, guami)
	for i := 0; i < len(ChinaMobileMNC); i++ {
		guami := models2.Guami{
			PlmnId: models2.PlmnIdNid{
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
	plmnId := models2.PlmnId{
		Mcc: "460", //中国
		Mnc: "00",  //中国移动
	}
	//对应Old AMF的port,生成一个测试用的UEContext
	supi := models2.Supi{
		PlmnId: plmnId,
		Msin:   "1357924680",
	}
	g5GUTI := models2.G5_GUTI{
		PlmnId: plmnId,
		AmfId: models2.AmfId{
			AmfRegionId: AMFContext.AmfId.AmfRegionId,
			AmfSetId:    AMFContext.AmfId.AmfSetId,
			AmfPointer:  AMFContext.AmfId.AmfPointer,
		},
		Tmsi: "00000000",
	}
	tmsi := models2.G5_S_Tmsi{
		AmfSetId:   AMFContext.AmfId.AmfSetId,
		AmfPointer: AMFContext.AmfId.AmfPointer,
		Tmsi:       "00000000",
	}
	ueContext := models2.AMFUe{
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

		Location: models2.UserLocation{},

		ServingAmfChanged:        false,
		UeContextTransferReqData: nil,

		AccessType:    map[models2.AccessType]bool{models2.G3PP_ACCESS: true, models2.NON_3_GPP_ACCESS: false},
		SmContextList: make(map[int32]*models2.SmContext),
		AMFRan:        nil,
		SeafData:      models2.SeafData{},
	}
	if port == config2.OldAmf {
		AMFContext.Ue[TransferG5_GUTI(g5GUTI)] = &ueContext
	}
}

//customized
//功能:随机生成一个中国移动的Plmn id
func generateRandomPlmnId() models2.PlmnId {
	var plmnid models2.PlmnId
	plmnid.Mcc = "460" //代表中国
	plmnid.Mnc = ChinaMobileMNC[rand.Intn(len(ChinaMobileMNC))]
	return plmnid
}

//功能: 根据ranuenagapid在对应的RAN中查找ranUE
func RANUEFindbyRANUENGAPID(ran *models2.AMFRan, ranUENGAPID int64) *models2.AMFUe {
	ue, ok := ran.RANUe[ranUENGAPID]
	if ok {
		return ue
	} else {
		return nil
	}

}

//功能：在对应的ran中建立一个新的ranue并进行对应的初始化
func NewRANUE(ran *models2.AMFRan, ranuengapid int64) (*models2.AMFUe, error) {
	ranUE := models2.AMFUe{}
	nas.InitUEFSM(ranUE)
	amfuengapid, ok := AMFUENGAPIDGenerator.ID()
	if ok == false {
		Logger.Error("[NGAP]Allocate AMF UE NGAP ID error")
		return nil, errors.New("Allocate AMF UE NGAP ID error")
	}
	ranUE.RanUeNgapId = ranuengapid
	ranUE.AmfUeNgapId = amfuengapid
	ranUE.AMFRan = ran
	ran.RANUe[ranuengapid] = &ranUE //这里函数返回后会不会自动释放ranUE呢？
	return &ranUE, nil
}

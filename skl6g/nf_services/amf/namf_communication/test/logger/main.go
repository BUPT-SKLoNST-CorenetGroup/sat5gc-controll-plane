package main

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"os"
)

var filePath = "./"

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
	file, _ := os.Create(filePath + fileName)
	writeSyncer := zapcore.AddSync(file)
	core := zapcore.NewCore(encoder, writeSyncer, zapcore.DebugLevel)
	logger := zap.New(core, zap.AddCaller())
	//sugarLogger := logger.Sugar()
	return logger
}
func main() {
	_, err := os.Open("./waaw.txt")
	logger := initLogger("test.log")
	logger.Debug("123",
		zap.Error(err),
	)
}

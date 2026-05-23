package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func NewLogger() *zap.Logger {
	// 1. กำหนด Encoder (ฟอร์แมตของ Log)
	// สำหรับไฟล์แนะนำเป็น JSON เพื่อให้ Log Monitor (เช่น Loki/Elastic) อ่านง่าย
	fileEncoder := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())

	consoleEncoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())

	// 2. กำหนดปลายทาง (Output)
	// เขียนลงไฟล์ (สร้างไฟล์ชื่อ app.log)
	logFile, _ := os.OpenFile("app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	fileWriter := zapcore.AddSync(logFile)
	// เขียนลง Console
	consoleWriter := zapcore.AddSync(os.Stdout)

	// 3. รวมสาย (Tee)
	core := zapcore.NewTee(
		zapcore.NewCore(fileEncoder, fileWriter, zap.InfoLevel),        // เชียนไฟล์เป็น JSON
		zapcore.NewCore(consoleEncoder, consoleWriter, zap.DebugLevel), // พ่นออก Terminal
	)

	return zap.New(core, zap.AddCaller())
}

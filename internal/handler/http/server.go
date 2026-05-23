package http

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"nongma-connect.com/api_v2/internal/handler"
	"nongma-connect.com/api_v2/internal/infrastructure/config"
)

type Server struct {
	app               *fiber.App
	cfg               *config.Config
	authHandler       *AuthHandler
	userHandler       *UserHandler
	meterWaterHandler *MeterWaterHandler
}

func NewServer(
	cfg *config.Config,
	authHandler *AuthHandler,
	userHandler *UserHandler,
	meterWaterHandler *MeterWaterHandler,
) *Server {
	// 1. ตั้งค่า Fiber App
	app := fiber.New(fiber.Config{
		AppName: "Nongma Connect API V2",
	})

	// 2. ใส่ Global Middleware
	app.Use(recover.New()) // กันแอปพังเวลาเกิด Panic
	app.Use(logger.New())  // พ่น Log การเข้าถึง API

	return &Server{
		app:               app,
		cfg:               cfg,
		authHandler:       authHandler,
		userHandler:       userHandler,
		meterWaterHandler: meterWaterHandler,
	}
}

// MapRoutes ทำหน้าที่จัดกลุ่มและเส้นทางของ API
func (s *Server) MapRoutes() {
	v2 := s.app.Group("/v2")
	auth := v2.Group("/auth")
	users := v2.Group("/users")
	waterSupplies := v2.Group("/water-supplies")

	// Auth Routes

	auth.Post("/login", s.authHandler.Login)
	auth.Post("/social", s.authHandler.SocialLogin)

	// User Routes

	// ใช้ Middleware
	users.Use(handler.AuthMiddleware(s.cfg.JWTSecret))
	users.Get("/", s.userHandler.GetUserByEmail)
	users.Get("/profile", s.userHandler.GetProfileByUserID)

	// Meter Water Routes
	meter := waterSupplies.Group("/meter-water")
	meter.Get("/:meter_id/history", s.meterWaterHandler.GetMeterReadingHistoryById)
	meter.Post("/:meter_id", s.meterWaterHandler.AddMeterReadingHandler)
	meter.Patch("/:meter_id", s.meterWaterHandler.UpdateMeterReadingHandler)
	meter.Get("/search", s.meterWaterHandler.MeterWaterSearch)
	meter.Get("/history", s.meterWaterHandler.GetMeterReadingHistory)

}

// Start ทำหน้าที่รัน Server ตาม Port ที่อยู่ใน Config
func (s *Server) Start() error {
	s.MapRoutes() // จดทะเบียน Route ก่อนเริ่ม
	addr := fmt.Sprintf(":%s", s.cfg.APP_PORT)
	return s.app.Listen(addr)
}

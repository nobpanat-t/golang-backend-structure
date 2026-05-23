package logger

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func LoggingMiddleware(log *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		path := c.Path()

		// 1. กำหนด Path ที่เป็นความลับ
		sensitivePaths := map[string]bool{
			"/api/v2/auth/login":          true,
			"/api/v2/auth/register":       true,
			"/api/v2/auth/reset-password": true,
		}

		// 2. จัดการเรื่อง Body
		var requestBody interface{}
		if sensitivePaths[path] {
			requestBody = "<REDACTED>"
		} else {
			// ดึง Body ออกมา
			bodyBytes := c.Body()
			if len(bodyBytes) > 0 {
				// พยายามเก็บเป็น string เพื่อให้ Zap เขียนลง JSON ง่ายๆ
				requestBody = string(bodyBytes)
			}
		}

		// 3. รัน Handler ตัวถัดไป
		err := c.Next()

		// 4. เก็บ Log หลังจากทำงานเสร็จ เพื่อให้ได้ Status Code และ Latency
		latency := time.Since(start)

		log.Info("api_request",
			zap.Int("status", c.Response().StatusCode()),
			zap.String("method", c.Method()),
			zap.String("path", path),
			zap.String("query", c.Context().QueryArgs().String()), // ดึง Query Params ทั้งหมด
			zap.Any("body", requestBody),
			zap.String("ip", c.IP()),
			zap.Duration("latency", latency),
			zap.String("user_agent", c.Get("User-Agent")),
		)

		return err
	}
}

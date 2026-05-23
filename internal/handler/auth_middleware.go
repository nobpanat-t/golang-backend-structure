package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. ดึง Token จาก Cookie ที่เราตั้งชื่อไว้ว่า "access-token"
		tokenString := c.Cookies("access-token")

		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: No token found",
			})
		}

		// 2. Parse และ Validate Token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: Invalid token",
			})
		}

		// 3. ดึง Claims ออกมา (เช่น user_id ที่เราฝังไว้ตอน Login)
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: Invalid claims",
			})
		}

		// 4. ฝากค่าไว้ใน Locals ของ Fiber เพื่อให้ Handler ตัวต่อๆ ไปดึงไปใช้ได้
		c.Locals("user_id", claims["user_id"])

		return c.Next()
	}
}

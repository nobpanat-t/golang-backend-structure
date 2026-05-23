package http

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"nongma-connect.com/api_v2/internal/usecase/auth"
)

type AuthHandler struct {
	authUsecase auth.AuthUsecase
	logger      *zap.Logger
}

func NewAuthHandler(u auth.AuthUsecase, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{authUsecase: u, logger: logger}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("cannot parse body", zap.Error(err))
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	token, err := h.authUsecase.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		h.logger.Error("login failed", zap.Error(err))
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	// Set Cookie ด้วย Fiber v2
	c.Cookie(&fiber.Cookie{
		Name:     "access-token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
		Secure:   true,
		SameSite: "Lax",
	})

	return c.JSON(fiber.Map{"message": "login success"})
}

func (h *AuthHandler) SocialLogin(c *fiber.Ctx) error {
	type SocialLoginRequest struct {
		ProviderName string `json:"provider_name"` // "google", "line", "facebook"
		ProviderRef  string `json:"provider_ref"`  // Auth Code ที่ได้จาก Flutter หรือ Web
	}

	var req SocialLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	token, err := h.authUsecase.SocialLogin(c.Context(), req.ProviderName, req.ProviderRef)
	if err != nil {
		h.logger.Error("social login failed", zap.String("provider", req.ProviderName), zap.Error(err))
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	// Set Cookie (เหมือนเดิม)
	c.Cookie(&fiber.Cookie{
		Name:     "access-token",
		Value:    token,
		HTTPOnly: true,
		Secure:   true,
	})

	return c.JSON(fiber.Map{"message": "login success"})
}

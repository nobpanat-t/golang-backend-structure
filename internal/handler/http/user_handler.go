package http

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"nongma-connect.com/api_v2/internal/usecase/user"
)

type UserHandler struct {
	userUsecase user.UserUsecase
	logger      *zap.Logger
}

func NewUserHandler(u user.UserUsecase, logger *zap.Logger) *UserHandler {
	return &UserHandler{userUsecase: u, logger: logger}
}

func (h *UserHandler) GetUserByEmail(c *fiber.Ctx) error {
	h.logger.Info("Request get user", zap.String("query", c.OriginalURL()))

	return c.JSON(fiber.Map{"message": "Get user succesful."})
}
func (h *UserHandler) GetProfileByUserID(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	profile, err := h.userUsecase.GetProfileByUserID(c.Context(), userID)

	if err != nil {
		h.logger.Error("get user failed", zap.Error(err))
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	if profile == nil {
		h.logger.Error("get user failed", zap.Error(err))
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}

	return c.JSON(fiber.Map{"message": "Get user succesful.", "data": profile})
}

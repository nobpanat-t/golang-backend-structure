package http

import (
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"nongma-connect.com/api_v2/internal/domain/entity"
	meterwater "nongma-connect.com/api_v2/internal/usecase/meter_water"
	"nongma-connect.com/api_v2/pkg/utils/exception"
)

type MeterWaterHandler struct {
	meterWaterUsecase meterwater.MeterWaterUsercase
	logger            *zap.Logger
}

var validate = validator.New()

func (h *MeterWaterHandler) GetMeterReadingHistory(c *fiber.Ctx) error {
	type queryParam struct {
		Period  string  `query:"period"`
		Cursor  *string `query:"cursor"`
		Limit   int     `query:"limit"`
		Keyword string  `query:"keyword"`
	}

	var param queryParam
	param.Limit = 10
	if err := c.QueryParser(&param); err != nil {
		h.logger.Error("get meter reading history failed", zap.Error(err))
		return c.Status(400).JSON(fiber.Map{"error": "failure to parse query parameter"})
	}

	result, err := h.meterWaterUsecase.GetMeterReadingHistory(c.Context(), param.Limit, param.Cursor, param.Period, param.Keyword)

	if err != nil {
		h.logger.Error("get meter reading history failed", zap.Error(err))
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"data": result})
}

func (h *MeterWaterHandler) UpdateMeterReadingHandler(c *fiber.Ctx) error {
	return h.AddMeterReadingHandler(c)
}

func (h *MeterWaterHandler) AddMeterReadingHandler(c *fiber.Ctx) error {
	dto := new(entity.MeterReadingRequestDTO)

	var appErr *exception.AppError

	if err := c.BodyParser(dto); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	if err := c.ParamsParser(dto); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if err := validate.Struct(dto); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if err := h.meterWaterUsecase.AddMeterReading(c.Context(), *dto); err != nil {

		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"message": appErr.Message,
				"code":    appErr.Code,
			})
		}

		return c.Status(400).JSON(fiber.Map{
			"message": err.Error(),
		})

	}

	return c.JSON(fiber.Map{"data": nil, "message": "insert or update meter reading successful."})
}

func (h *MeterWaterHandler) GetMeterReadingHistoryById(c *fiber.Ctx) error {
	ctx := c.Context()
	type queryParam struct {
		MeterId string `params:"meter_id"`
		Period  string `params:"period"`
	}

	var param queryParam
	if err := c.ParamsParser(&param); err != nil {
		h.logger.Error("search meter water failed", zap.Error(err))
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if err := c.QueryParser(&param); err != nil {
		h.logger.Error("search meter water failed", zap.Error(err))
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	result, err := h.meterWaterUsecase.GetMeterReadingHistoryById(ctx, param.MeterId, param.Period)
	if err != nil {
		h.logger.Error("get meter reading history failed", zap.Error(err))
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"data": result})
}

func (h *MeterWaterHandler) MeterWaterSearch(c *fiber.Ctx) error {
	ctx := c.Context()

	type queryParam struct {
		Keyword string  `query:"keyword"`
		Cursor  *string `query:"cursor"`
		Limit   int     `query:"limit"`
	}

	var param queryParam
	param.Keyword = ""
	param.Limit = 10
	if err := c.QueryParser(&param); err != nil {
		h.logger.Error("search meter water failed", zap.Error(err))
		return c.Status(400).JSON(fiber.Map{"error": "failure to parse query parameter"})
	}

	result, error := h.meterWaterUsecase.Search(ctx, param.Cursor, param.Limit, param.Keyword)
	if error != nil {
		h.logger.Error("search meter water failed", zap.Error(error))
		return c.Status(400).JSON(fiber.Map{"error": error.Error()})
	}
	return c.JSON(fiber.Map{"data": result})
}
func NewMeterWaterHandler(logger *zap.Logger, mw meterwater.MeterWaterUsercase) *MeterWaterHandler {
	return &MeterWaterHandler{logger: logger, meterWaterUsecase: mw}
}

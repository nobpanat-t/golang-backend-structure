package meterwater

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"nongma-connect.com/api_v2/internal/domain/entity"
	"nongma-connect.com/api_v2/internal/domain/repository"
)

type MeterWaterUsercase interface {
	Search(ctx context.Context, cursor *string, limit int, keyword string) (*entity.MeterWaterPagination, error)
	GetMeterReadingHistoryById(ctx context.Context, id string, period string) (*entity.ReadingHistoryPrevNCurrent, error)
	AddMeterReading(ctx context.Context, dto entity.MeterReadingRequestDTO) error
	EditMeterReading(ctx context.Context, dto entity.MeterReadingRequestDTO) error
	GetMeterReadingHistory(ctx context.Context, limit int, cursor *string, period string, keyword string) (*entity.ReadingHistoryPagination, error)
}

type meterWaterUsecaseImpl struct {
	meterWaterRepo repository.MeterWaterRepository
	logger         *zap.Logger
}

// GetMeterReadingHistory implements [MeterWaterUsercase].
func (m *meterWaterUsecaseImpl) GetMeterReadingHistory(ctx context.Context, limit int, cursor *string, period string, keyword string) (*entity.ReadingHistoryPagination, error) {
	return m.meterWaterRepo.GetMeterReadingHistory(ctx, limit, cursor, period, keyword)
}

// EditMeterReading implements [MeterWaterUsercase].
func (m *meterWaterUsecaseImpl) EditMeterReading(ctx context.Context, dto entity.MeterReadingRequestDTO) error {
	return m.AddMeterReading(ctx, dto)
}

// AddMeterReading implements [MeterWaterUsercase].
func (m *meterWaterUsecaseImpl) AddMeterReading(ctx context.Context, dto entity.MeterReadingRequestDTO) error {
	previous, err := m.meterWaterRepo.GetPrevoiusMeterReadingById(ctx, dto.MeterId)
	if err == nil && previous != nil {
		if dto.ReadingAmount < previous.Current {
			return errors.New("reading amount must be greater than or equal to previous reading amount")
		}
	}

	if err != nil {
		return err
	}

	return m.meterWaterRepo.InsertMeterReading(ctx, dto)
}

// GetMeterReadingHistoryById implements [MeterWaterUsercase].
func (m *meterWaterUsecaseImpl) GetMeterReadingHistoryById(ctx context.Context, id string, period string) (*entity.ReadingHistoryPrevNCurrent, error) {
	return m.meterWaterRepo.GetMeterReadingHistoryById(ctx, id, period)
}

// Search implements [MeterWaterUsercase].
func (m *meterWaterUsecaseImpl) Search(ctx context.Context, cursor *string, limit int, keyword string) (*entity.MeterWaterPagination, error) {
	return m.meterWaterRepo.SearchMeterWater(ctx, cursor, limit, keyword)
}

func NewMeterWaterUsecase(mwRepo repository.MeterWaterRepository, logger *zap.Logger) MeterWaterUsercase {
	return &meterWaterUsecaseImpl{meterWaterRepo: mwRepo, logger: logger}
}

package repository

import (
	"context"

	"nongma-connect.com/api_v2/internal/domain/entity"
)

type MeterWaterRepository interface {
	SearchMeterWater(ctx context.Context, cursor *string, limit int, keyword string) (*entity.MeterWaterPagination, error)
	GetMeterReadingHistory(ctx context.Context, limit int, cursor *string, period string, keyword string) (*entity.ReadingHistoryPagination, error)
	GetMeterReadingHistoryById(ctx context.Context, id string, period string) (*entity.ReadingHistoryPrevNCurrent, error)
	GetPrevoiusMeterReadingById(ctx context.Context, id string) (*entity.ReadingHistoryEntity, error)
	InsertMeterReading(ctx context.Context, dto entity.MeterReadingRequestDTO) error
	UpdateMeterReading(ctx context.Context, dto entity.MeterReadingRequestDTO) error
}

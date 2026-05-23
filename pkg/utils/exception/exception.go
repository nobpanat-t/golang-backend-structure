package exception

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// AppError โครงสร้าง Error หลักของระบบ
type AppError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Code       string `json:"code"`
}

// Error ทำให้ AppError ใช้งานเป็น error interface ได้
func (e *AppError) Error() string {
	return e.Message
}

// New สร้าง AppError ใหม่
func New(statusCode int, message string, code string) *AppError {
	return &AppError{
		StatusCode: statusCode,
		Message:    message,
		Code:       code,
	}
}

// MapSQLError แปลง SQL Error เป็น AppError
func MapSQLError(err error) error {
	if err == nil {
		return nil
	}

	// กรณีไม่พบข้อมูล
	if errors.Is(err, pgx.ErrNoRows) {
		return New(http.StatusNotFound, "Data not found", "NOT_FOUND")
	}

	// กรณี Error จาก Postgres (เช่น Duplicate)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		fmt.Printf("Debug SQL Error: %s\n", pgErr.Code)
		switch pgErr.Code {
		case "23505": // Unique Violation
			return New(http.StatusConflict, "Data already exists", "DUPLICATE")
		case "23503": // Foreign Key Violation
			return New(http.StatusBadRequest, "Related data not found", "FK_VIOLATION")
		}
	}

	// กรณี Error อื่นๆ ที่ไม่ได้ระบุไว้
	return New(http.StatusInternalServerError, "Internal server error", "INTERNAL_SERVER_ERROR")
}

package database

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"nongma-connect.com/api_v2/internal/infrastructure/config"
)

// NewPostgresPool ทำหน้าที่สร้าง Connection Pool และคืนค่าเป็น *pgxpool.Pool
func NewPostgresPool(cfg *config.Config) (*pgxpool.Pool, error) {
	encodedPassword := url.QueryEscape(cfg.DB_PASSWORD)
	// 1. สร้าง Connection String (DSN)
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DB_USER,
		encodedPassword,
		cfg.DB_HOST,
		cfg.DB_PORT,
		cfg.DB_NAME,
	)

	// 2. แปลง DSN เป็น Config ของ pgxpool
	dbConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// 3. ตั้งค่า Connection Pool Settings
	dbConfig.MaxConns = 25                        // จำนวน connection สูงสุด
	dbConfig.MinConns = 5                         // จำนวน connection ขั้นต่ำที่เปิดค้างไว้
	dbConfig.MaxConnLifetime = 5 * time.Minute    // อายุสูงสุดของแต่ละ connection
	dbConfig.MaxConnIdleTime = 2 * time.Minute    // เวลาสูงสุดที่ connection ว่างงานได้
	dbConfig.HealthCheckPeriod = 30 * time.Second // รอบการตรวจสอบความพร้อมของ connection

	// 4. สร้าง Pool
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// 5. ทดสอบ Ping เพื่อความมั่นใจ
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("✅ Connected to Postgres [%s] via pgxpool successfully", cfg.DB_NAME)
	return pool, nil
}

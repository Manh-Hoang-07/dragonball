// Package db mở kết nối GORM tới PostgreSQL và cấu hình pool.
//
// Đây là điểm mở DB duy nhất của service. Muốn đổi driver/pool thì chỉ
// sửa tại đây. Mọi repo trong internal/*/postgres dùng *gorm.DB trả về
// từ Open, không tự mở kết nối.
//
// DSN nhận dạng keyword: host=... port=... user=... password=... dbname=...
// sslmode=disable (xem config.PGConfig.DSN).
package db

import (
	"fmt"
	"log/slog"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Open mở kết nối PostgreSQL qua gorm.io/driver/postgres (pgx stdlib)
// và đặt giới hạn pool giống các service còn lại (50 open / 10 idle).
func Open(dsn string, log *slog.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect db: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	if log != nil {
		log.Info("db connected")
	}
	return db, nil
}

// Close đóng pool của *gorm.DB. Dùng trong app.Shutdown.
func Close(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// cmd/server/main.go
package main

import (
	stdlog "log"

	"github.com/gin-gonic/gin"
	"github.com/yourorg/qrworkflow/internal/config"
	"github.com/yourorg/qrworkflow/internal/db"
	"github.com/yourorg/qrworkflow/internal/handler"
	"github.com/yourorg/qrworkflow/internal/logger"
	"go.uber.org/zap"
)

func main() {
	// 1) Загрузить конфиг
	cfg, err := config.Load()
	if err != nil {
		stdlog.Fatalf("failed to load config: %v", err)
	}

	// 2) Инициализировать zap-логгер
	zapLogger := logger.New(cfg)
	defer zapLogger.Sync()

	// 3) Подключиться к БД

	database, err := db.NewPostgres(cfg)
	if err != nil {
		zapLogger.Fatal("failed to connect to db", zap.Error(err))
	}
	sqlDB, err := database.DB()
	if err != nil {
		zapLogger.Fatal("failed to get raw sql DB from GORM", zap.Error(err))
	}
	defer sqlDB.Close()

	// 4) Настроить Gin и маршруты
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// Передаём в рутер объекты подключения к БД, логгер и конфиг
	handler.RegisterRoutes(r, database, zapLogger, cfg)

	// 5) Запустить сервер
	addr := cfg.Server.Address
	zapLogger.Info("Starting server", zap.String("address", addr))
	if err := r.Run(addr); err != nil {
		zapLogger.Fatal("server error", zap.Error(err))
	}
}

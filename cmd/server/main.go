package main

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/qrworkflow/internal/config"
	"github.com/yourorg/qrworkflow/internal/db"
	"github.com/yourorg/qrworkflow/internal/handler"
	"github.com/yourorg/qrworkflow/internal/logger"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg)
	defer log.Sync()

	dbConn := db.Connect(cfg)
	defer func() {
		sqlDB, _ := dbConn.DB()
		sqlDB.Close()
	}()

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	handler.RegisterRoutes(r, dbConn, log, cfg)

	addr := cfg.Server.Address
	log.Info("Starting server", zap.String("address", addr))
	r.Run(addr)
}

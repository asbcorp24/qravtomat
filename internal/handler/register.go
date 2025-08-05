package handler

import (
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "go.uber.org/zap"
    "github.com/yourorg/qrworkflow/internal/config"
    "github.com/yourorg/qrworkflow/internal/middleware"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB, log *zap.Logger, cfg *config.Config) {
    authMW := middleware.JWTAuth(cfg)
    api := r.Group("/api", authMW)
    {
        api.POST("/details", createDetailHandler(db, log))
        api.GET("/details/:id", getDetailHandler(db, log))
        api.PUT("/details/:id/scan", scanDetailHandler(db, log))
        api.GET("/reports/equipment", equipmentReportHandler(db, log))
    }
}

package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "go.uber.org/zap"
)

func createDetailHandler(db *gorm.DB, log *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        c.JSON(http.StatusCreated, gin.H{"message": "create detail"})
    }
}

func getDetailHandler(db *gorm.DB, log *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"message": "get detail"})
    }
}

func scanDetailHandler(db *gorm.DB, log *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"message": "scan detail"})
    }
}

func equipmentReportHandler(db *gorm.DB, log *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"message": "equipment report"})
    }
}

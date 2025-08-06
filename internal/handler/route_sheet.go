// internal/handler/route_sheet.go
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/qrworkflow/internal/models"
	"gorm.io/gorm"
)

func GetRouteSheet(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		etpID, err := uuid.Parse(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID"})
			return
		}

		var sheet models.ETP
		if err := db.
			Preload("Detail").
			Preload("Operations", func(tx *gorm.DB) *gorm.DB { return tx.Order("ordinal") }).
			Preload("Operations.OperationType").
			Preload("Operations.Equipments").
			First(&sheet, "etp_id = ?", etpID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, sheet)
	}
}

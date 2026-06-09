package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db *gorm.DB
}

func newHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	type ComponentStatus struct {
		Status string `json:"status"`
	}

	components := make(map[string]ComponentStatus)
	overallStatus := "ok"

	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.Ping() != nil {
		components["database"] = ComponentStatus{Status: "error"}
		overallStatus = "degraded"
	} else {
		components["database"] = ComponentStatus{Status: "ok"}
	}

	data := map[string]interface{}{
		"status":     overallStatus,
		"components": components,
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    data,
	})
}


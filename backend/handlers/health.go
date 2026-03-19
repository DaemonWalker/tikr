package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"totp-server/db"
)

// HealthHandler 健康检查处理器
type HealthHandler struct {
	db *db.DB
}

// NewHealthHandler 创建健康检查处理器
func NewHealthHandler(database *db.DB) *HealthHandler {
	return &HealthHandler{
		db: database,
	}
}

// HealthCheck 健康检查
func (h *HealthHandler) HealthCheck(c echo.Context) error {
	detail := c.QueryParam("detail") == "true"

	status := "healthy"
	httpStatus := http.StatusOK

	response := map[string]interface{}{
		"status":    status,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}

	if detail {
		checks := make(map[string]interface{})

		// 数据库检查
		dbCheck := map[string]interface{}{
			"status": "up",
		}
		start := time.Now()
		if err := h.db.Ping(); err != nil {
			dbCheck["status"] = "down"
			dbCheck["error"] = err.Error()
			status = "unhealthy"
			httpStatus = http.StatusServiceUnavailable
		} else {
			dbCheck["response_time_ms"] = time.Since(start).Milliseconds()
		}
		checks["database"] = dbCheck

		response["checks"] = checks
		response["status"] = status
	}

	return c.JSON(httpStatus, response)
}

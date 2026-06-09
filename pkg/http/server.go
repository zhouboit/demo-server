package http

import (
	"time"

	"github.com/bozhou/dome-server/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func NewHTTPServer(cfg *config.Config, healthHandler *HealthHandler, heartbeatHandler *HeartbeatHandler, serviceHandler *ServiceHandler, logger *logrus.Logger) *gin.Engine {
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery(), loggingMiddleware(logger))

	v1 := engine.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.HealthCheck)
		v1.POST("/heartbeat", heartbeatHandler.ReportHeartbeat)
		v1.GET("/heartbeat/:service_id/latest", heartbeatHandler.GetLatestHeartbeat)
		v1.GET("/heartbeat/:service_id/history", heartbeatHandler.GetHeartbeatHistory)
		v1.GET("/services", serviceHandler.ListServices)
		v1.GET("/services/:service_id", serviceHandler.GetServiceStatus)
	}

	return engine
}

func loggingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Infof("HTTP method=%s path=%s status=%d duration=%v client_ip=%s",
			c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start), c.ClientIP())
	}
}

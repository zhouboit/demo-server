package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/bozhou/dome-server/internal/config"
	"github.com/bozhou/dome-server/pkg/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Server struct {
	httpServer *http.Server
	logger     *logrus.Logger
}

func NewServer(cfg *config.Config, db *gorm.DB, svc *service.Services, logger *logrus.Logger) *Server {
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery(), loggingMiddleware(logger))

	v1 := engine.Group("/api/v1")
	{
		hh := newHealthHandler(db)
		bh := newHeartbeatHandler(svc.Heartbeat, svc.Node)
		sh := newServiceHandler(svc.Node)

		v1.GET("/health", hh.HealthCheck)
		v1.POST("/heartbeat", bh.ReportHeartbeat)
		v1.GET("/heartbeat/:service_id/latest", bh.GetLatestHeartbeat)
		v1.GET("/heartbeat/:service_id/history", bh.GetHeartbeatHistory)
		v1.GET("/services", sh.ListServices)
		v1.GET("/services/:service_id", sh.GetServiceStatus)
	}

	return &Server{
		httpServer: &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.HTTP.Port),
			Handler: engine,
		},
		logger: logger,
	}
}

func (s *Server) Start() error {
	s.logger.Infof("HTTP server listening on %s", s.httpServer.Addr)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func loggingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Infof("HTTP method=%s path=%s status=%d duration=%v client_ip=%s",
			c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start), c.ClientIP())
	}
}

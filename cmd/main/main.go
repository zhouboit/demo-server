package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcserver "github.com/bozhou/dome-server/pkg/grpc"
	"github.com/bozhou/dome-server/pkg/service"

	"github.com/bozhou/dome-server/internal/config"
	"github.com/bozhou/dome-server/internal/db"
	"github.com/bozhou/dome-server/internal/logger"
	httpserver "github.com/bozhou/dome-server/pkg/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.InitLogger(&logger.Config{
		Level:  cfg.Log.Level,
		Format: cfg.Log.Format,
	})

	log.WithFields(map[string]interface{}{
		"name":    cfg.App.Name,
		"version": cfg.App.Version,
	}).Info("Starting application")

	database, err := db.InitDatabase(cfg, log)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Repositories
	heartbeatRepo := service.NewHeartbeatRepository(database)
	nodeRepo := service.NewServiceNodeRepository(database)

	// Services
	heartbeatSvc := service.NewHeartbeatService(heartbeatRepo, nodeRepo, log)
	nodeSvc := service.NewNodeService(nodeRepo, log)

	// Background cleanup routine
	cleanupCtx, cleanupCancel := context.WithCancel(context.Background())
	defer cleanupCancel()
	go nodeSvc.StartCleanupRoutine(cleanupCtx, 60*time.Second)

	// gRPC server
	grpcSrv := grpcserver.NewGRPCServer(heartbeatSvc, nodeSvc, log)
	grpcLis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPC.Port))
	if err != nil {
		log.Fatalf("Failed to listen on gRPC port: %v", err)
	}
	go func() {
		log.Infof("gRPC server listening on :%d", cfg.GRPC.Port)
		if err := grpcSrv.Serve(grpcLis); err != nil {
			log.Errorf("gRPC server error: %v", err)
		}
	}()

	// HTTP server
	healthHandler := httpserver.NewHealthHandler(database)
	heartbeatHandler := httpserver.NewHeartbeatHandler(heartbeatSvc, nodeSvc)
	serviceHandler := httpserver.NewServiceHandler(nodeSvc)
	httpEngine := httpserver.NewHTTPServer(cfg, healthHandler, heartbeatHandler, serviceHandler, log)

	httpSrv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler: httpEngine,
	}
	go func() {
		log.Infof("HTTP server listening on :%d", cfg.HTTP.Port)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Errorf("HTTP server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Infof("Received signal: %v, shutting down...", sig)

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	cleanupCancel()

	httpSrv.Shutdown(shutdownCtx)
	grpcSrv.GracefulStop()

	sqlDB, _ := database.DB()
	if sqlDB != nil {
		sqlDB.Close()
	}

	log.Info("Server stopped")
}

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcserver "github.com/bozhou/dome-server/pkg/grpc"
	httpserver "github.com/bozhou/dome-server/pkg/http"
	"github.com/bozhou/dome-server/pkg/service"

	"github.com/bozhou/dome-server/internal/config"
	"github.com/bozhou/dome-server/internal/db"
	"github.com/bozhou/dome-server/internal/logger"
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
		"name": cfg.App.Name, "version": cfg.App.Version,
	}).Info("Starting application")

	database, err := db.InitDatabase(cfg, log)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	svc := service.NewServices(database, log)

	cleanupCtx, cleanupCancel := context.WithCancel(context.Background())
	defer cleanupCancel()
	svc.StartCleanup(cleanupCtx)

	grpcSrv, err := grpcserver.NewServer(cfg.GRPC.Port, svc.Heartbeat, svc.Node, log)
	if err != nil {
		log.Fatalf("Failed to create gRPC server: %v", err)
	}
	go grpcSrv.Start()

	httpSrv := httpserver.NewServer(cfg, database, svc, log)
	go func() {
		if err := httpSrv.Start(); err != nil {
			log.Errorf("HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Infof("Received signal: %v, shutting down...", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cleanupCancel()
	httpSrv.Shutdown(ctx)
	grpcSrv.GracefulStop()

	if sqlDB, _ := database.DB(); sqlDB != nil {
		sqlDB.Close()
	}

	log.Info("Server stopped")
}

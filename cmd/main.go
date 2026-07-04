package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	appconfig "github.com/vhgomes/go-s3-uploader/internal/config"
	"github.com/vhgomes/go-s3-uploader/internal/handlers"
	"github.com/vhgomes/go-s3-uploader/internal/server"
	"github.com/vhgomes/go-s3-uploader/internal/services"
	"github.com/vhgomes/go-s3-uploader/internal/utils"
	"go.uber.org/zap"
)

func main() {
	if err := godotenv.Load(); err != nil {
		utils.Warn("No .env file found, using system environment variables")
	}

	cfg := appconfig.Load()

	s3Service, err := services.NewS3Service(cfg)
	if err != nil {
		utils.Error("Failed to create S3 service", err)
		os.Exit(1)
	}

	uploadService := services.NewUploadService(s3Service.GetClient(), cfg)
	presignedService := services.NewPresignedService(s3Service.GetClient(), cfg)

	bucketHandler := handlers.NewBucketHandler(s3Service)
	uploadHandler := handlers.NewUploadHandler(uploadService, presignedService)

	utils.Info("Starting server", zap.String("host", cfg.Server.Host), zap.String("port", cfg.Server.Port))
	utils.Info("S3 config", zap.String("bucket", cfg.S3.UploadBucket))
	utils.Info("AWS config", zap.String("endpoint", cfg.AWS.EndpointURL))

	router := server.SetupRouter(cfg, bucketHandler, uploadHandler)

	addr := cfg.Server.Host + ":" + cfg.Server.Port
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		utils.Info("Server Running", zap.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Error("Failed to start server", err)
			os.Exit(1)
		}
	}()

	sig := <-quit
	utils.Info("Shutting down gracefully...", zap.Any("signal", sig))

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		utils.Error("Server forced to shutdown", err)
		os.Exit(1)
	}

	utils.Info("Server exited gracefully")
}

// Criar bucket padrão
// aws --endpoint-url=http://localhost:4566 s3 mb s3://uploads
//
// Listar buckets
// aws --endpoint-url=http://localhost:4566 s3 ls

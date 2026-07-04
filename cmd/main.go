package main

import (
	"context"
	"log"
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
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	cfg := appconfig.Load()

	s3Service, err := services.NewS3Service(cfg)
	if err != nil {
		log.Fatalf("Failed to create S3 service: %v", err)
	}

	uploadService := services.NewUploadService(s3Service.GetClient(), cfg)
	presignedService := services.NewPresignedService(s3Service.GetClient(), cfg)

	bucketHandler := handlers.NewBucketHandler(s3Service)
	uploadHandler := handlers.NewUploadHandler(uploadService, presignedService)

	log.Printf("Starting server on %s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("S3 Bucket: %s", cfg.S3.UploadBucket)
	log.Printf("AWS Endpoint: %s", cfg.AWS.EndpointURL)

	router := server.SetupRouter(bucketHandler, uploadHandler)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("Server Running on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	sig := <-quit
	log.Printf("Received signal %v, shutting down gracefully...", sig)

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}

// Criar bucket padrão
// aws --endpoint-url=http://localhost:4566 s3 mb s3://uploads
//
// Listar buckets
// aws --endpoint-url=http://localhost:4566 s3 ls

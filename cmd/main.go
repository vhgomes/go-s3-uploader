package main

import (
	"context"
	"github.com/joho/godotenv"
	appconfig "github.com/vhgomes/go-s3-uploader/internal/config"
	"github.com/vhgomes/go-s3-uploader/internal/handlers"
	"github.com/vhgomes/go-s3-uploader/internal/server"
	"github.com/vhgomes/go-s3-uploader/internal/services"
	"log"
	"time"
)

func main() {
	// inicializando o context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// carregando o .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	cfg := appconfig.Load()

	s3Service, err := services.NewS3Service(cfg)
	if err != nil {
		log.Fatalf("Failed to create S3 service: %v", err)
	}

	// Inicializar upload service
	uploadService := services.NewUploadService(s3Service.GetClient(), cfg)
	presignedService := services.NewPresignedService(s3Service.GetClient(), cfg)

	// Inicializar handlers
	bucketHandler := handlers.NewBucketHandler(s3Service)
	uploadHandler := handlers.NewUploadHandler(uploadService, presignedService)

	log.Printf("Starting server on %s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("S3 Bucket: %s", cfg.S3.UploadBucket)
	log.Printf("AWS Endpoint: %s", cfg.AWS.EndpointURL)

	router := server.SetupRouter(ctx, bucketHandler, uploadHandler)

	log.Println("Server Running on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

// Criar bucket padrão
// aws --endpoint-url=http://localhost:4566 s3 mb s3://uploads
//
// Listar buckets
// aws --endpoint-url=http://localhost:4566 s3 ls

package main

import (
	"context"
	"github.com/joho/godotenv"
	"github.com/vhgomes/go-s3-uploader/internal/config"
	"github.com/vhgomes/go-s3-uploader/internal/server"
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

	cfg := config.Load()

	log.Printf("Starting server on %s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("S3 Bucket: %s", cfg.S3.UploadBucket)
	log.Printf("AWS Endpoint: %s", cfg.AWS.EndpointURL)

	router := server.SetupRouter(ctx)
	log.Println("Server Running on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

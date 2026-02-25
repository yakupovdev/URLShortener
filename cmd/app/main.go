package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/yakupovdev/URLShortener/internal/adapter/postgres"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
	}

	pgURL := os.Getenv("POSTGRES_URL")

	pgConn, err := postgres.NewConnection(ctx, pgURL)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL: ", err)
	}
	defer pgConn.Close(ctx)

	log.Println("Successfully connected to PostgreSQL")
}

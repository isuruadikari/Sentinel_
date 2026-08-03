package main

import (
	"log"

	"sentinel/hq/db"
)

func main() {
	// Database connection URL for local PostgreSQL
	dbURL := "postgres://localhost:5432/sentinel_db?sslmode=disable"

	if err := db.InitDB(dbURL); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Start HQ gRPC server on port 50051
	StartGRPCServer(":50051")
}

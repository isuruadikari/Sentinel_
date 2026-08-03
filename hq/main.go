package main

import (
	"log"

	"sentinel/hq/db"
)

func main() {
	dbURL := "postgres://localhost:5432/sentinel_db?sslmode=disable"

	if err := db.InitDB(dbURL); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Run gRPC Server in a separate Goroutine
	go func() {
		StartGRPCServer(":50051")
	}()

	// Run REST API Server on port 8080
	StartRESTServer(":8080")
}

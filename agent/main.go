package main

import (
	"context"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "sentinel/proto"
)

func main() {
	log.Println("Starting Sentinel Agent Daemon...")

	serverID, err := os.Hostname()
	if err != nil {
		serverID = "agent-node-01"
	}

	targetServices := []string{"cron", "docker", "postgres", "code"}
	hqAddress := "localhost:50051"

	for {
		log.Printf("Attempting to connect to HQ at %s...\n", hqAddress)

		conn, err := grpc.Dial(
			hqAddress,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithBlock(),
			grpc.WithTimeout(3*time.Second),
		)

		if err != nil {
			log.Printf("Failed to connect to HQ: %v. Retrying in 5 seconds...\n", err)
			time.Sleep(5 * time.Second)
			continue
		}

		client := pb.NewMonitorServiceClient(conn)
		stream, err := client.StreamMetrics(context.Background())
		if err != nil {
			log.Printf("Failed to create metrics stream: %v. Retrying in 5 seconds...\n", err)
			conn.Close()
			time.Sleep(5 * time.Second)
			continue
		}

		log.Println("Successfully connected to HQ. Streaming metrics...")

		ticker := time.NewTicker(5 * time.Second)
		streamFailed := false

		for range ticker.C {
			sysMetrics, err := CollectSystemMetrics()
			if err != nil {
				log.Printf("Error collecting system metrics: %v\n", err)
				continue
			}

			svcMetrics, err := CollectServiceMetrics(targetServices)
			if err != nil {
				log.Printf("Error collecting service metrics: %v\n", err)
				continue
			}

			report := &pb.MetricReport{
				ServerId:  serverID,
				Timestamp: time.Now().Unix(),
				System:    sysMetrics,
				Services:  svcMetrics,
			}

			if err := stream.Send(report); err != nil {
				log.Printf("Error streaming metrics to HQ: %v. Reconnecting...\n", err)
				streamFailed = true
				break
			}

			log.Println("Metrics successfully streamed to HQ.")
		}

		ticker.Stop()
		conn.Close()

		if streamFailed {
			time.Sleep(2 * time.Second)
		}
	}
}

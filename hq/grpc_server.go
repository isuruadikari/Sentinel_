package main

import (
	"io"
	"log"
	"net"

	"google.golang.org/grpc"

	"sentinel/hq/db"
	pb "sentinel/proto"
)

type server struct {
	pb.UnimplementedMonitorServiceServer
}

func (s *server) StreamMetrics(stream pb.MonitorService_StreamMetricsServer) error {
	log.Println("New Agent client connected to gRPC stream...")

	for {
		report, err := stream.Recv()
		if err == io.EOF {
			log.Println("Agent closed the connection stream.")
			return stream.SendAndClose(&pb.ReportResponse{
				Success: true,
				Message: "Metrics stream completed successfully",
			})
		}
		if err != nil {
			log.Printf("Error receiving metric stream: %v\n", err)
			return err
		}

		log.Printf("Received metrics from Server ID: %s", report.ServerId)

		// Save incoming metric stream to PostgreSQL database
		if err := db.SaveMetricReport(report); err != nil {
			log.Printf("[DB ERROR] Failed to save metrics: %v\n", err)
		} else {
			log.Printf("[DB STORED] Server ID: %s | CPU: %.2f%% | RAM Used: %d MB\n",
				report.ServerId,
				report.System.CpuUsagePercent,
				report.System.MemoryUsed/(1024*1024),
			)
		}
	}
}

func StartGRPCServer(port string) {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterMonitorServiceServer(grpcServer, &server{})

	log.Printf("HQ gRPC Server running on port %s...\n", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC server: %v", err)
	}
}

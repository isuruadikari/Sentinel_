package main

import (
	"io"
	"log"
	"net"

	"google.golang.org/grpc"

	pb "sentinel/proto"
)

// Server structure implementing gRPC MonitorService
type server struct {
	pb.UnimplementedMonitorServiceServer
}

// StreamMetrics receives real-time metric streams from Agents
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

		// Print incoming metrics to HQ console for verification
		log.Printf("[HQ RECEIVED] Server ID: %s | CPU: %.2f%% | RAM Used: %d MB | Services Monitored: %d\n",
			report.ServerId,
			report.System.CpuUsagePercent,
			report.System.MemoryUsed/(1024*1024),
			len(report.Services),
		)
	}
}

// StartGRPCServer initializes and runs the gRPC listener on the given port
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

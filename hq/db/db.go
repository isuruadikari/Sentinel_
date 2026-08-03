package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	pb "sentinel/proto"
)

var Pool *pgxpool.Pool

// InitDB initializes PostgreSQL connection pool and executes schema migration
func InitDB(connString string) error {
	var err error
	Pool, err = pgxpool.New(context.Background(), connString)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %w", err)
	}

	if err := Pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("unable to ping database: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL Database!")
	return nil
}

// SaveMetricReport saves the incoming protobuf metric report into PostgreSQL
func SaveMetricReport(report *pb.MetricReport) error {
	ctx := context.Background()
	tx, err := Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	reportTime := time.Unix(report.Timestamp, 0)

	// 1. Upsert Server Status
	_, err = tx.Exec(ctx, `
		INSERT INTO servers (server_id, last_seen, status)
		VALUES ($1, $2, 'Online')
		ON CONFLICT (server_id) 
		DO UPDATE SET last_seen = $2, status = 'Online';
	`, report.ServerId, reportTime)
	if err != nil {
		return fmt.Errorf("failed to upsert server: %w", err)
	}

	// 2. Insert System Metrics
	if sys := report.System; sys != nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO system_metrics (
				server_id, timestamp, cpu_usage_percent, 
				memory_total, memory_used, memory_free, memory_available, 
				disk_total, disk_used, disk_free
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);
		`, report.ServerId, reportTime, sys.CpuUsagePercent,
			sys.MemoryTotal, sys.MemoryUsed, sys.MemoryFree, sys.MemoryAvailable,
			sys.DiskTotal, sys.DiskUsed, sys.DiskFree)
		if err != nil {
			return fmt.Errorf("failed to insert system metrics: %w", err)
		}
	}

	// 3. Insert Service Metrics
	for _, svc := range report.Services {
		_, err = tx.Exec(ctx, `
			INSERT INTO service_metrics (
				server_id, timestamp, service_name, is_running, cpu_usage_percent, memory_used
			) VALUES ($1, $2, $3, $4, $5, $6);
		`, report.ServerId, reportTime, svc.Name, svc.IsRunning, svc.CpuUsagePercent, svc.MemoryUsed)
		if err != nil {
			return fmt.Errorf("failed to insert service metrics: %w", err)
		}
	}

	return tx.Commit(ctx)
}

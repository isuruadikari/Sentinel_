package db

import (
	"context"
	"time"
)

// ServerStatus represents basic server info
type ServerStatus struct {
	ServerID string    `json:"server_id"`
	LastSeen time.Time `json:"last_seen"`
	Status   string    `json:"status"`
}

// SystemStatsResponse represents the latest stats for a server
type SystemStatsResponse struct {
	ServerID        string    `json:"server_id"`
	Timestamp       time.Time `json:"timestamp"`
	CPUUsagePercent float64   `json:"cpu_usage_percent"`
	MemoryTotal     uint64    `json:"memory_total"`
	MemoryUsed      uint64    `json:"memory_used"`
	MemoryFree      uint64    `json:"memory_free"`
	MemoryAvailable uint64    `json:"memory_available"`
	DiskTotal       uint64    `json:"disk_total"`
	DiskUsed        uint64    `json:"disk_used"`
	DiskFree        uint64    `json:"disk_free"`
}

// ServiceStatusResponse represents a single service status
type ServiceStatusResponse struct {
	ServiceName     string    `json:"service_name"`
	IsRunning       bool      `json:"is_running"`
	CPUUsagePercent float64   `json:"cpu_usage_percent"`
	MemoryUsed      uint64    `json:"memory_used"`
	Timestamp       time.Time `json:"timestamp"`
}

// GetAllServers fetches list of all registered servers
func GetAllServers() ([]ServerStatus, error) {
	// Initialize as an empty slice instead of nil to avoid JSON 'null' response
	servers := []ServerStatus{}

	rows, err := Pool.Query(context.Background(), `
		SELECT server_id, last_seen, 
		       CASE WHEN last_seen > NOW() - INTERVAL '30 seconds' THEN 'Online' ELSE 'Offline' END AS status
		FROM servers 
		ORDER BY last_seen DESC;
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var s ServerStatus
		if err := rows.Scan(&s.ServerID, &s.LastSeen, &s.Status); err != nil {
			return nil, err
		}
		servers = append(servers, s)
	}

	return servers, nil
}

// GetLatestStats fetches latest system metrics for a server
func GetLatestStats(serverID string) (*SystemStatsResponse, error) {
	row := Pool.QueryRow(context.Background(), `
		SELECT server_id, timestamp, cpu_usage_percent, memory_total, memory_used, memory_free, memory_available, disk_total, disk_used, disk_free
		FROM system_metrics
		WHERE server_id = $1
		ORDER BY timestamp DESC
		LIMIT 1;
	`, serverID)

	var s SystemStatsResponse
	err := row.Scan(&s.ServerID, &s.Timestamp, &s.CPUUsagePercent, &s.MemoryTotal, &s.MemoryUsed, &s.MemoryFree, &s.MemoryAvailable, &s.DiskTotal, &s.DiskUsed, &s.DiskFree)
	if err != nil {
		return nil, err
	}

	return &s, nil
}

// GetLatestServices fetches latest service statuses for a server
func GetLatestServices(serverID string) ([]ServiceStatusResponse, error) {
	rows, err := Pool.Query(context.Background(), `
		SELECT DISTINCT ON (service_name) service_name, is_running, cpu_usage_percent, memory_used, timestamp
		FROM service_metrics
		WHERE server_id = $1
		ORDER BY service_name, timestamp DESC;
	`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []ServiceStatusResponse
	for rows.Next() {
		var s ServiceStatusResponse
		if err := rows.Scan(&s.ServiceName, &s.IsRunning, &s.CPUUsagePercent, &s.MemoryUsed, &s.Timestamp); err != nil {
			return nil, err
		}
		services = append(services, s)
	}

	return services, nil
}

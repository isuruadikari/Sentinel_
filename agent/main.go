package main

import (
	"fmt"
	"log"
	"time"
)

func main() {
	log.Println("Starting Sentinel Agent...")

	// Target services to monitor (e.g., cron, docker, postgres, code, etc.)
	targetServices := []string{"cron", "docker", "postgres", "code"}

	// Run metric collection loop every 5 seconds
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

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

		// Print collected data to console
		fmt.Println("-------------------------------------------")
		fmt.Printf("Timestamp: %d\n", time.Now().Unix())
		fmt.Printf("CPU Usage: %.2f%%\n", sysMetrics.CpuUsagePercent)
		fmt.Printf("RAM Used: %d MB / Total: %d MB\n", sysMetrics.MemoryUsed/(1024*1024), sysMetrics.MemoryTotal/(1024*1024))
		fmt.Printf("Disk Used: %d GB / Total: %d GB\n", sysMetrics.DiskUsed/(1024*1024*1024), sysMetrics.DiskTotal/(1024*1024*1024))

		fmt.Println("Monitored Services:")
		for _, svc := range svcMetrics {
			fmt.Printf("  - %s | Running: %v | CPU: %.2f%% | RAM: %d MB\n",
				svc.Name, svc.IsRunning, svc.CpuUsagePercent, svc.MemoryUsed/(1024*1024))
		}
	}
}

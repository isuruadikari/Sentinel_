package main

import (
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"

	pb "sentinel/proto"
)

// CollectSystemMetrics gathers host-level CPU, Memory, and Disk stats.
func CollectSystemMetrics() (*pb.SystemMetrics, error) {
	// CPU usage percentage
	cpuPercents, err := cpu.Percent(time.Second, false)
	var cpuUsage float64
	if err == nil && len(cpuPercents) > 0 {
		cpuUsage = cpuPercents[0]
	}

	// Memory stats
	vMem, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	// Disk stats for root partition
	diskStat, err := disk.Usage("/")
	if err != nil {
		return nil, err
	}

	return &pb.SystemMetrics{
		CpuUsagePercent: cpuUsage,
		MemoryTotal:     vMem.Total,
		MemoryUsed:      vMem.Used,
		MemoryFree:      vMem.Free,
		MemoryAvailable: vMem.Available,
		DiskTotal:       diskStat.Total,
		DiskUsed:        diskStat.Used,
		DiskFree:        diskStat.Free,
	}, nil
}

// CollectServiceMetrics monitors specific target processes provided in targetServices list.
func CollectServiceMetrics(targetServices []string) ([]*pb.ServiceMetrics, error) {
	processes, err := process.Processes()
	if err != nil {
		return nil, err
	}

	// Map to track running status and metrics for target services
	metricsMap := make(map[string]*pb.ServiceMetrics)
	for _, name := range targetServices {
		metricsMap[strings.ToLower(name)] = &pb.ServiceMetrics{
			Name:            name,
			IsRunning:       false,
			CpuUsagePercent: 0,
			MemoryUsed:      0,
		}
	}

	// Iterate through running system processes
	for _, proc := range processes {
		procName, err := proc.Name()
		if err != nil {
			continue
		}

		lowerProcName := strings.ToLower(procName)

		// Check if this process matches any of our monitored services
		for targetName, serviceMetric := range metricsMap {
			if strings.Contains(lowerProcName, targetName) {
				serviceMetric.IsRunning = true

				cpuPct, err := proc.CPUPercent()
				if err == nil {
					serviceMetric.CpuUsagePercent += cpuPct
				}

				memInfo, err := proc.MemoryInfo()
				if err == nil && memInfo != nil {
					serviceMetric.MemoryUsed += memInfo.RSS
				}
			}
		}
	}

	var result []*pb.ServiceMetrics
	for _, metric := range metricsMap {
		result = append(result, metric)
	}

	return result, nil
}

// Package monitoring provides system monitoring capabilities
package monitoring

import (
	"context"
	"log"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

type SystemMetrics struct {
	Timestamp    time.Time         `json:"timestamp"`
	CPU          CPUMetrics        `json:"cpu"`
	Memory       MemoryMetrics     `json:"memory"`
	Disk         []DiskMetrics     `json:"disk"`
	Network      NetworkMetrics    `json:"network"`
	OS           string            `json:"os"`
	Architecture string            `json:"architecture"`
}

type CPUMetrics struct {
	UsagePercent float64 `json:"usage_percent"`
	Cores        int     `json:"cores"`
}

type MemoryMetrics struct {
	Total       uint64  `json:"total"`
	Available   uint64  `json:"available"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"used_percent"`
}

type DiskMetrics struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Total       uint64  `json:"total"`
	Free        uint64  `json:"free"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"used_percent"`
}

type NetworkMetrics struct {
	BytesSent   uint64 `json:"bytes_sent"`
	BytesRecv   uint64 `json:"bytes_recv"`
	PacketsSent uint64 `json:"packets_sent"`
	PacketsRecv uint64 `json:"packets_recv"`
}

type SystemMonitor struct {
	interval time.Duration
	metrics  chan SystemMetrics
}

func NewSystemMonitor(interval time.Duration) *SystemMonitor {
	return &SystemMonitor{
		interval: interval,
		metrics:  make(chan SystemMetrics, 100),
	}
}

func (sm *SystemMonitor) Start(ctx context.Context) {
	ticker := time.NewTicker(sm.interval)
	defer ticker.Stop()

	log.Println("System monitoring started")

	for {
		select {
		case <-ctx.Done():
			log.Println("System monitoring stopped")
			return
		case <-ticker.C:
			metrics := sm.collectMetrics()
			select {
			case sm.metrics <- metrics:
			default:
			}
		}
	}
}

func (sm *SystemMonitor) collectMetrics() SystemMetrics {
	metrics := SystemMetrics{
		Timestamp:    time.Now(),
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
	}

	if cpuPercent, err := cpu.Percent(time.Second, false); err == nil && len(cpuPercent) > 0 {
		metrics.CPU.UsagePercent = cpuPercent[0]
		metrics.CPU.Cores = runtime.NumCPU()
	}

	if memInfo, err := mem.VirtualMemory(); err == nil {
		metrics.Memory.Total = memInfo.Total
		metrics.Memory.Available = memInfo.Available
		metrics.Memory.Used = memInfo.Used
		metrics.Memory.UsedPercent = memInfo.UsedPercent
	}

	if partitions, err := disk.Partitions(false); err == nil {
		for _, partition := range partitions {
			if usage, err := disk.Usage(partition.Mountpoint); err == nil {
				metrics.Disk = append(metrics.Disk, DiskMetrics{
					Device:      partition.Device,
					Mountpoint:  partition.Mountpoint,
					Total:       usage.Total,
					Free:        usage.Free,
					Used:        usage.Used,
					UsedPercent: usage.UsedPercent,
				})
			}
		}
	}

	if netIO, err := net.IOCounters(false); err == nil && len(netIO) > 0 {
		metrics.Network.BytesSent = netIO[0].BytesSent
		metrics.Network.BytesRecv = netIO[0].BytesRecv
		metrics.Network.PacketsSent = netIO[0].PacketsSent
		metrics.Network.PacketsRecv = netIO[0].PacketsRecv
	}

	return metrics
}

func (sm *SystemMonitor) GetMetrics() <-chan SystemMetrics {
	return sm.metrics
}

func (sm *SystemMonitor) GetCurrentMetrics() SystemMetrics {
	return sm.collectMetrics()
}

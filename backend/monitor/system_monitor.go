package monitor

import (
	"devdumbiewall/backend/models"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

type SystemMonitor struct {
	lastDiskRead  uint64
	lastDiskWrite uint64
	lastNetSent   uint64
	lastNetRecv   uint64
	lastCheckTime time.Time
}

func NewSystemMonitor() *SystemMonitor {
	return &SystemMonitor{
		lastCheckTime: time.Now(),
	}
}

// GetSystemMetrics retrieves current system metrics
func (sm *SystemMonitor) GetSystemMetrics() (*models.SystemMetrics, error) {
	now := time.Now()
	timeDelta := now.Sub(sm.lastCheckTime).Seconds()
	if timeDelta == 0 {
		timeDelta = 1 // Prevent division by zero
	}

	metrics := &models.SystemMetrics{
		Timestamp: now,
	}

	// CPU Usage
	cpuPercents, err := cpu.Percent(time.Second, false)
	if err == nil && len(cpuPercents) > 0 {
		metrics.CPUUsage = cpuPercents[0]
	}

	// Memory Usage
	vmem, err := mem.VirtualMemory()
	if err == nil {
		metrics.RAMUsage = vmem.UsedPercent
		metrics.RAMUsedGB = float64(vmem.Used) / (1024 * 1024 * 1024)
		metrics.RAMTotalGB = float64(vmem.Total) / (1024 * 1024 * 1024)
	}

	// Disk I/O
	ioCounters, err := disk.IOCounters()
	if err == nil && len(ioCounters) > 0 {
		var totalRead, totalWrite uint64
		for _, counter := range ioCounters {
			totalRead += counter.ReadBytes
			totalWrite += counter.WriteBytes
		}

		if sm.lastDiskRead > 0 {
			readDelta := float64(totalRead - sm.lastDiskRead)
			writeDelta := float64(totalWrite - sm.lastDiskWrite)
			metrics.DiskReadMBps = (readDelta / timeDelta) / (1024 * 1024)
			metrics.DiskWriteMBps = (writeDelta / timeDelta) / (1024 * 1024)
		}

		sm.lastDiskRead = totalRead
		sm.lastDiskWrite = totalWrite
	}

	// Network I/O
	netCounters, err := net.IOCounters(false)
	if err == nil && len(netCounters) > 0 {
		totalSent := netCounters[0].BytesSent
		totalRecv := netCounters[0].BytesRecv

		if sm.lastNetSent > 0 {
			sentDelta := float64(totalSent - sm.lastNetSent)
			recvDelta := float64(totalRecv - sm.lastNetRecv)
			metrics.NetSentMBps = (sentDelta / timeDelta) / (1024 * 1024)
			metrics.NetRecvMBps = (recvDelta / timeDelta) / (1024 * 1024)
		}

		sm.lastNetSent = totalSent
		sm.lastNetRecv = totalRecv
	}

	// System Uptime
	uptime, err := host.Uptime()
	if err == nil {
		metrics.Uptime = int64(uptime)
	}

	sm.lastCheckTime = now
	return metrics, nil
}

// GetTopProcesses retrieves the top N processes by CPU or memory usage
func (sm *SystemMonitor) GetTopProcesses(limit int, sortBy string) ([]models.ProcessInfo, error) {
	processes, err := process.Processes()
	if err != nil {
		return nil, err
	}

	var processInfos []models.ProcessInfo

	for _, p := range processes {
		name, _ := p.Name()
		cpuPercent, _ := p.CPUPercent()
		memInfo, _ := p.MemoryInfo()
		status, _ := p.Status()
		createTime, _ := p.CreateTime()

		var memMB float64
		if memInfo != nil {
			memMB = float64(memInfo.RSS) / (1024 * 1024)
		}

		processInfos = append(processInfos, models.ProcessInfo{
			PID:         p.Pid,
			Name:        name,
			CPUPercent:  cpuPercent,
			MemoryMB:    memMB,
			Status:      status[0],
			CreatedTime: createTime,
		})
	}

	// Sort processes
	if sortBy == "cpu" {
		sortProcessesByCPU(processInfos)
	} else {
		sortProcessesByMemory(processInfos)
	}

	// Return top N
	if limit > 0 && limit < len(processInfos) {
		return processInfos[:limit], nil
	}

	return processInfos, nil
}

// GetDriveInfo retrieves information about all storage drives
func (sm *SystemMonitor) GetDriveInfo() ([]models.DriveInfo, error) {
	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, err
	}

	var drives []models.DriveInfo

	for _, partition := range partitions {
		usage, err := disk.Usage(partition.Mountpoint)
		if err != nil {
			continue
		}

		drives = append(drives, models.DriveInfo{
			Path:        partition.Mountpoint,
			Device:      partition.Device,
			Fstype:      partition.Fstype,
			TotalGB:     float64(usage.Total) / (1024 * 1024 * 1024),
			UsedGB:      float64(usage.Used) / (1024 * 1024 * 1024),
			FreeGB:      float64(usage.Free) / (1024 * 1024 * 1024),
			UsedPercent: usage.UsedPercent,
		})
	}

	return drives, nil
}

// GetPlatformInfo returns basic platform information
func (sm *SystemMonitor) GetPlatformInfo() map[string]string {
	hostInfo, _ := host.Info()

	info := map[string]string{
		"os":           runtime.GOOS,
		"arch":         runtime.GOARCH,
		"hostname":     hostInfo.Hostname,
		"platform":     hostInfo.Platform,
		"platformVersion": hostInfo.PlatformVersion,
		"kernelVersion":   hostInfo.KernelVersion,
	}

	return info
}

// Helper functions for sorting
func sortProcessesByCPU(processes []models.ProcessInfo) {
	for i := 0; i < len(processes)-1; i++ {
		for j := i + 1; j < len(processes); j++ {
			if processes[i].CPUPercent < processes[j].CPUPercent {
				processes[i], processes[j] = processes[j], processes[i]
			}
		}
	}
}

func sortProcessesByMemory(processes []models.ProcessInfo) {
	for i := 0; i < len(processes)-1; i++ {
		for j := i + 1; j < len(processes); j++ {
			if processes[i].MemoryMB < processes[j].MemoryMB {
				processes[i], processes[j] = processes[j], processes[i]
			}
		}
	}
}

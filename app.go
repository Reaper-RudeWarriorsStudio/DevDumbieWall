package main

import (
	"context"
	"devdumbiewall/backend/models"
	"devdumbiewall/backend/monitor"
	"devdumbiewall/backend/scanner"
	"fmt"
	"time"
)

// App struct
type App struct {
	ctx            context.Context
	systemMonitor  *monitor.SystemMonitor
	serverMonitor  *monitor.ServerMonitor
	driveScanner   *scanner.DriveScanner
	metricsHistory []models.SystemMetrics
	maxHistory     int
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		systemMonitor:  monitor.NewSystemMonitor(),
		serverMonitor:  monitor.NewServerMonitor(1000),
		driveScanner:   scanner.NewDriveScanner(),
		metricsHistory: make([]models.SystemMetrics, 0),
		maxHistory:     100, // Keep last 100 metrics snapshots
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Add some sample servers for demonstration
	a.serverMonitor.AddSampleServers()

	// Start periodic metrics collection
	go a.collectMetricsPeriodically()
}

// Collect metrics every 2 seconds
func (a *App) collectMetricsPeriodically() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		metrics, err := a.systemMonitor.GetSystemMetrics()
		if err == nil {
			a.metricsHistory = append(a.metricsHistory, *metrics)

			// Keep only the last N metrics
			if len(a.metricsHistory) > a.maxHistory {
				a.metricsHistory = a.metricsHistory[len(a.metricsHistory)-a.maxHistory:]
			}
		}
	}
}

// System Monitoring Methods

// GetSystemMetrics returns current system metrics
func (a *App) GetSystemMetrics() (*models.SystemMetrics, error) {
	return a.systemMonitor.GetSystemMetrics()
}

// GetMetricsHistory returns historical metrics data
func (a *App) GetMetricsHistory() []models.SystemMetrics {
	return a.metricsHistory
}

// GetTopProcesses returns the top N processes
func (a *App) GetTopProcesses(limit int, sortBy string) ([]models.ProcessInfo, error) {
	return a.systemMonitor.GetTopProcesses(limit, sortBy)
}

// GetDriveInfo returns information about all drives
func (a *App) GetDriveInfo() ([]models.DriveInfo, error) {
	return a.systemMonitor.GetDriveInfo()
}

// GetPlatformInfo returns platform information
func (a *App) GetPlatformInfo() map[string]string {
	return a.systemMonitor.GetPlatformInfo()
}

// Server Monitoring Methods

// GetAllServersStatus returns the status of all monitored servers
func (a *App) GetAllServersStatus() ([]models.ServerStatus, error) {
	return a.serverMonitor.GetAllServersStatus()
}

// GetServerStatus returns the status of a specific server
func (a *App) GetServerStatus(name string) (*models.ServerStatus, error) {
	return a.serverMonitor.GetServerStatus(name)
}

// GetLogs returns recent log entries
func (a *App) GetLogs(limit int) []models.LogEntry {
	return a.serverMonitor.GetLogs(limit)
}

// AddServer adds a new server to monitor
func (a *App) AddServer(name, serverType, processName, logPath string, port int) {
	a.serverMonitor.AddServer(monitor.ServerConfig{
		Name:        name,
		Type:        serverType,
		ProcessName: processName,
		LogPath:     logPath,
		Port:        port,
	})
}

// RemoveServer removes a server from monitoring
func (a *App) RemoveServer(name string) {
	a.serverMonitor.RemoveServer(name)
}

// AddLogEntry manually adds a log entry (useful for testing)
func (a *App) AddLogEntry(source, level, message string) {
	a.serverMonitor.AddLog(models.LogEntry{
		Timestamp: time.Now(),
		Source:    source,
		Level:     level,
		Message:   message,
	})
}

// Drive Scanning Methods

// ScanDrive performs a full drive scan
func (a *App) ScanDrive(drivePath string, maxDepth int, findLargeFiles bool, largeFileSizeMB float64, findDuplicates bool, duplicateMinSizeMB float64) (*models.ScanResult, error) {
	options := scanner.ScanOptions{
		MaxDepth:           maxDepth,
		FindLargeFiles:     findLargeFiles,
		LargeFileSizeMB:    largeFileSizeMB,
		FindDuplicates:     findDuplicates,
		DuplicateMinSizeMB: duplicateMinSizeMB,
	}

	return a.driveScanner.ScanDrive(drivePath, options)
}

// GetScanProgress returns the current scan progress
func (a *App) GetScanProgress() models.ScanProgress {
	return a.driveScanner.GetProgress()
}

// StopScan stops the current scan
func (a *App) StopScan() {
	a.driveScanner.Stop()
}

// Utility Methods

// Greet returns a greeting for testing
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, DevDumbieWall is ready!", name)
}

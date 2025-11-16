package monitor

import (
	"bufio"
	"devdumbiewall/backend/models"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type ServerMonitor struct {
	servers      map[string]*ServerConfig
	logs         []models.LogEntry
	maxLogs      int
	mu           sync.RWMutex
}

type ServerConfig struct {
	Name         string
	Type         string
	ProcessName  string // Process name to monitor
	LogPath      string // Path to log file
	Port         int    // Port to check
	CheckCommand string // Custom command to check status
}

func NewServerMonitor(maxLogs int) *ServerMonitor {
	return &ServerMonitor{
		servers: make(map[string]*ServerConfig),
		logs:    make([]models.LogEntry, 0),
		maxLogs: maxLogs,
	}
}

// AddServer registers a new server/service to monitor
func (sm *ServerMonitor) AddServer(config ServerConfig) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.servers[config.Name] = &config
}

// RemoveServer unregisters a server from monitoring
func (sm *ServerMonitor) RemoveServer(name string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.servers, name)
}

// GetServerStatus retrieves the status of a specific server
func (sm *ServerMonitor) GetServerStatus(name string) (*models.ServerStatus, error) {
	sm.mu.RLock()
	config, exists := sm.servers[name]
	sm.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("server %s not found", name)
	}

	status := &models.ServerStatus{
		Name:             config.Name,
		Type:             config.Type,
		LastChecked:      time.Now(),
		PerformanceStats: make(map[string]interface{}),
		Errors:           make([]string, 0),
	}

	// Check if process is running
	isRunning := sm.isProcessRunning(config.ProcessName)
	if isRunning {
		status.Status = "running"
		status.Uptime = sm.getProcessUptime(config.ProcessName)
	} else {
		status.Status = "stopped"
	}

	// If custom check command is provided, run it
	if config.CheckCommand != "" {
		output, err := sm.runCheckCommand(config.CheckCommand)
		if err != nil {
			status.Errors = append(status.Errors, err.Error())
			status.Status = "error"
		} else {
			status.PerformanceStats["checkOutput"] = output
		}
	}

	// Parse recent logs for errors
	if config.LogPath != "" {
		errors := sm.parseRecentLogErrors(config.LogPath, 10)
		status.Errors = append(status.Errors, errors...)
	}

	return status, nil
}

// GetAllServersStatus retrieves the status of all monitored servers
func (sm *ServerMonitor) GetAllServersStatus() ([]models.ServerStatus, error) {
	sm.mu.RLock()
	serverNames := make([]string, 0, len(sm.servers))
	for name := range sm.servers {
		serverNames = append(serverNames, name)
	}
	sm.mu.RUnlock()

	var statuses []models.ServerStatus
	for _, name := range serverNames {
		status, err := sm.GetServerStatus(name)
		if err == nil {
			statuses = append(statuses, *status)
		}
	}

	return statuses, nil
}

// GetLogs retrieves recent log entries
func (sm *ServerMonitor) GetLogs(limit int) []models.LogEntry {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if limit > 0 && limit < len(sm.logs) {
		return sm.logs[len(sm.logs)-limit:]
	}

	return sm.logs
}

// AddLog adds a new log entry
func (sm *ServerMonitor) AddLog(entry models.LogEntry) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.logs = append(sm.logs, entry)

	// Trim logs if exceeds max
	if len(sm.logs) > sm.maxLogs {
		sm.logs = sm.logs[len(sm.logs)-sm.maxLogs:]
	}
}

// WatchLogFile watches a log file and adds new entries
func (sm *ServerMonitor) WatchLogFile(serverName, logPath string, stopChan chan bool) {
	file, err := os.Open(logPath)
	if err != nil {
		sm.AddLog(models.LogEntry{
			Timestamp: time.Now(),
			Source:    serverName,
			Level:     "error",
			Message:   fmt.Sprintf("Failed to open log file: %s", err.Error()),
		})
		return
	}
	defer file.Close()

	// Seek to end of file
	file.Seek(0, 2)

	scanner := bufio.NewScanner(file)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stopChan:
			return
		case <-ticker.C:
			for scanner.Scan() {
				line := scanner.Text()
				entry := sm.parseLogLine(serverName, line)
				sm.AddLog(entry)
			}
		}
	}
}

// Helper: Check if a process is running by name
func (sm *ServerMonitor) isProcessRunning(processName string) bool {
	if processName == "" {
		return false
	}

	processes, err := os.ReadDir("/proc")
	if err != nil {
		// Fallback for Windows/macOS
		return sm.isProcessRunningFallback(processName)
	}

	for _, proc := range processes {
		if !proc.IsDir() {
			continue
		}

		cmdlinePath := fmt.Sprintf("/proc/%s/cmdline", proc.Name())
		data, err := os.ReadFile(cmdlinePath)
		if err == nil && strings.Contains(string(data), processName) {
			return true
		}
	}

	return false
}

// Fallback process check for non-Linux systems
func (sm *ServerMonitor) isProcessRunningFallback(processName string) bool {
	var cmd *exec.Cmd

	switch os.Getenv("GOOS") {
	case "windows":
		cmd = exec.Command("tasklist", "/FI", fmt.Sprintf("IMAGENAME eq %s", processName))
	default:
		cmd = exec.Command("pgrep", "-x", processName)
	}

	output, err := cmd.Output()
	return err == nil && len(output) > 0
}

// Helper: Get process uptime (placeholder implementation)
func (sm *ServerMonitor) getProcessUptime(processName string) int64 {
	// This is a simplified implementation
	// In production, you'd track process start time
	return 0
}

// Helper: Run a custom check command
func (sm *ServerMonitor) runCheckCommand(command string) (string, error) {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return "", fmt.Errorf("empty command")
	}

	cmd := exec.Command(parts[0], parts[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}

	return string(output), nil
}

// Helper: Parse recent log errors
func (sm *ServerMonitor) parseRecentLogErrors(logPath string, limit int) []string {
	file, err := os.Open(logPath)
	if err != nil {
		return []string{fmt.Sprintf("Failed to open log file: %s", err.Error())}
	}
	defer file.Close()

	var errors []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(strings.ToLower(line), "error") ||
			strings.Contains(strings.ToLower(line), "critical") ||
			strings.Contains(strings.ToLower(line), "fatal") {
			errors = append(errors, line)
			if len(errors) >= limit {
				break
			}
		}
	}

	return errors
}

// Helper: Parse a log line into a LogEntry
func (sm *ServerMonitor) parseLogLine(source, line string) models.LogEntry {
	entry := models.LogEntry{
		Timestamp: time.Now(),
		Source:    source,
		Level:     "info",
		Message:   line,
	}

	// Simple level detection
	lowerLine := strings.ToLower(line)
	if strings.Contains(lowerLine, "error") {
		entry.Level = "error"
	} else if strings.Contains(lowerLine, "warning") || strings.Contains(lowerLine, "warn") {
		entry.Level = "warning"
	} else if strings.Contains(lowerLine, "critical") || strings.Contains(lowerLine, "fatal") {
		entry.Level = "critical"
	}

	return entry
}

// Example: Add some sample game servers for testing
func (sm *ServerMonitor) AddSampleServers() {
	sm.AddServer(ServerConfig{
		Name:        "Minecraft Server",
		Type:        "game-server",
		ProcessName: "java",
		LogPath:     "/var/log/minecraft/latest.log",
		Port:        25565,
	})

	sm.AddServer(ServerConfig{
		Name:        "CS:GO Server",
		Type:        "game-server",
		ProcessName: "srcds_linux",
		LogPath:     "/var/log/csgo/console.log",
		Port:        27015,
	})

	sm.AddServer(ServerConfig{
		Name:        "Web API",
		Type:        "web-service",
		ProcessName: "node",
		LogPath:     "/var/log/api/app.log",
		Port:        3000,
	})
}

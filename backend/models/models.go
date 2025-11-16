package models

import "time"

// SystemMetrics represents real-time system performance data
type SystemMetrics struct {
	Timestamp     time.Time `json:"timestamp"`
	CPUUsage      float64   `json:"cpuUsage"`      // Percentage (0-100)
	RAMUsage      float64   `json:"ramUsage"`      // Percentage (0-100)
	RAMUsedGB     float64   `json:"ramUsedGB"`     // GB
	RAMTotalGB    float64   `json:"ramTotalGB"`    // GB
	DiskReadMBps  float64   `json:"diskReadMBps"`  // MB/s
	DiskWriteMBps float64   `json:"diskWriteMBps"` // MB/s
	NetSentMBps   float64   `json:"netSentMBps"`   // MB/s
	NetRecvMBps   float64   `json:"netRecvMBps"`   // MB/s
	Uptime        int64     `json:"uptime"`        // Seconds
}

// ProcessInfo represents information about a running process
type ProcessInfo struct {
	PID         int32   `json:"pid"`
	Name        string  `json:"name"`
	CPUPercent  float64 `json:"cpuPercent"`
	MemoryMB    float64 `json:"memoryMB"`
	Status      string  `json:"status"`
	CreatedTime int64   `json:"createdTime"`
}

// ServerStatus represents the status of a monitored server/service
type ServerStatus struct {
	Name          string    `json:"name"`
	Type          string    `json:"type"` // e.g., "game-server", "web-service"
	Status        string    `json:"status"` // "running", "stopped", "error"
	LastChecked   time.Time `json:"lastChecked"`
	Uptime        int64     `json:"uptime"`
	PlayerCount   int       `json:"playerCount,omitempty"`
	MaxPlayers    int       `json:"maxPlayers,omitempty"`
	ResponseTime  int64     `json:"responseTime"` // milliseconds
	Errors        []string  `json:"errors"`
	PerformanceStats map[string]interface{} `json:"performanceStats"`
}

// LogEntry represents a log entry from a monitored service
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"`
	Level     string    `json:"level"` // "info", "warning", "error", "critical"
	Message   string    `json:"message"`
	Details   string    `json:"details,omitempty"`
}

// FileInfo represents information about a file or directory
type FileInfo struct {
	Path            string    `json:"path"`
	Name            string    `json:"name"`
	SizeMB          float64   `json:"sizeMB"`
	SizeGB          float64   `json:"sizeGB"`
	ModifiedTime    time.Time `json:"modifiedTime"`
	AccessedTime    time.Time `json:"accessedTime"`
	IsDirectory     bool      `json:"isDirectory"`
	FileCount       int       `json:"fileCount,omitempty"`      // For directories
	Extension       string    `json:"extension,omitempty"`
}

// DuplicateFileGroup represents a group of duplicate files
type DuplicateFileGroup struct {
	Hash         string     `json:"hash"`
	Files        []FileInfo `json:"files"`
	TotalSizeMB  float64    `json:"totalSizeMB"`
	WastedSpaceMB float64   `json:"wastedSpaceMB"` // Total size minus one file
	Count        int        `json:"count"`
}

// FileCategory represents a categorized group of files
type FileCategory struct {
	Category    string     `json:"category"` // e.g., "Old Installers", "Crash Dumps", "Large Files"
	Description string     `json:"description"`
	Files       []FileInfo `json:"files"`
	TotalSizeMB float64    `json:"totalSizeMB"`
	TotalSizeGB float64    `json:"totalSizeGB"`
	SafeToDelete bool      `json:"safeToDelete"`
	RiskLevel   string     `json:"riskLevel"` // "safe", "caution", "danger"
}

// DirectoryStats represents statistics for a directory
type DirectoryStats struct {
	Path        string  `json:"path"`
	Name        string  `json:"name"`
	SizeMB      float64 `json:"sizeMB"`
	SizeGB      float64 `json:"sizeGB"`
	FileCount   int     `json:"fileCount"`
	SubDirCount int     `json:"subDirCount"`
	Percentage  float64 `json:"percentage"` // Percentage of parent or drive
	Children    []DirectoryStats `json:"children,omitempty"`
	SafetyLevel string  `json:"safetyLevel"` // "safe", "caution", "critical"
	IsSystem    bool    `json:"isSystem"`
}

// DriveInfo represents information about a storage drive
type DriveInfo struct {
	Path        string  `json:"path"`
	Device      string  `json:"device"`
	Fstype      string  `json:"fstype"`
	TotalGB     float64 `json:"totalGB"`
	UsedGB      float64 `json:"usedGB"`
	FreeGB      float64 `json:"freeGB"`
	UsedPercent float64 `json:"usedPercent"`
}

// ScanResult represents the complete result of a drive scan
type ScanResult struct {
	ScanTime        time.Time           `json:"scanTime"`
	Drive           DriveInfo           `json:"drive"`
	TopDirectories  []DirectoryStats    `json:"topDirectories"`
	LargeFiles      []FileInfo          `json:"largeFiles"`
	DuplicateGroups []DuplicateFileGroup `json:"duplicateGroups"`
	Categories      []FileCategory      `json:"categories"`
	TotalScannedMB  float64             `json:"totalScannedMB"`
	TotalScannedGB  float64             `json:"totalScannedGB"`
	FilesScanned    int                 `json:"filesScanned"`
	DirsScanned     int                 `json:"dirsScanned"`
}

// ScanProgress represents the progress of an ongoing scan
type ScanProgress struct {
	CurrentPath     string  `json:"currentPath"`
	FilesScanned    int     `json:"filesScanned"`
	DirsScanned     int     `json:"dirsScanned"`
	TotalSizeMB     float64 `json:"totalSizeMB"`
	Percentage      float64 `json:"percentage"`
	IsComplete      bool    `json:"isComplete"`
	Error           string  `json:"error,omitempty"`
}

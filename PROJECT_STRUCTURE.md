# DevDumbieWall - Project Structure

Complete guide to the codebase organization and file purposes.

## Directory Tree

```
DevDumbieWall/
├── backend/
│   ├── models/
│   │   └── models.go               # All data structures and types
│   ├── monitor/
│   │   ├── system_monitor.go       # System metrics collection (CPU, RAM, etc.)
│   │   └── server_monitor.go       # Server/service monitoring framework
│   └── scanner/
│       └── drive_scanner.go        # Drive analysis and file categorization
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   │   ├── Dashboard.svelte    # Main dashboard with real-time charts
│   │   │   ├── StorageAudit.svelte # Drive analysis interface
│   │   │   ├── Logs.svelte         # Log viewer and server status
│   │   │   └── charts/
│   │   │       ├── LineChart.svelte # Reusable line chart component
│   │   │       └── TreeMap.svelte   # Tree map visualization
│   │   ├── App.svelte              # Root component with navigation
│   │   ├── main.js                 # Frontend entry point
│   │   └── style.css               # Global styles
│   ├── wailsjs/                    # Auto-generated Wails bindings
│   ├── index.html                  # HTML template
│   ├── package.json                # NPM dependencies
│   ├── vite.config.js              # Vite bundler configuration
│   └── svelte.config.js            # Svelte configuration
├── app.go                          # Wails application logic and bindings
├── main.go                         # Application entry point
├── go.mod                          # Go module dependencies
├── wails.json                      # Wails project configuration
├── build.sh                        # Linux/macOS build script
├── build.bat                       # Windows build script
├── .gitignore                      # Git ignore rules
├── README.md                       # Full documentation
├── QUICKSTART.md                   # Quick start guide
└── PROJECT_STRUCTURE.md            # This file
```

## Backend Components

### Models (`backend/models/models.go`)

Defines all data structures:

- `SystemMetrics` - Real-time system performance data
- `ProcessInfo` - Process information
- `ServerStatus` - Server/service status
- `LogEntry` - Log entries
- `FileInfo` - File metadata
- `DuplicateFileGroup` - Duplicate file groups
- `FileCategory` - File categorization
- `DirectoryStats` - Directory statistics
- `DriveInfo` - Storage drive information
- `ScanResult` - Complete scan results
- `ScanProgress` - Scan progress tracking

### System Monitor (`backend/monitor/system_monitor.go`)

**Purpose**: Collects real-time system metrics

**Key Functions**:
- `GetSystemMetrics()` - Current CPU, RAM, disk I/O, network stats
- `GetTopProcesses()` - Top processes by CPU or memory
- `GetDriveInfo()` - All storage drive information
- `GetPlatformInfo()` - System and platform details

**Dependencies**: `github.com/shirou/gopsutil/v3`

### Server Monitor (`backend/monitor/server_monitor.go`)

**Purpose**: Monitors custom servers/services and aggregates logs

**Key Functions**:
- `AddServer()` - Register a new server to monitor
- `GetServerStatus()` - Get status of specific server
- `GetAllServersStatus()` - Get all server statuses
- `GetLogs()` - Retrieve recent log entries
- `WatchLogFile()` - Monitor log file for new entries
- `AddSampleServers()` - Add demo servers for testing

**Features**:
- Process monitoring by name
- Log file watching and parsing
- Custom check commands
- Error detection in logs

### Drive Scanner (`backend/scanner/drive_scanner.go`)

**Purpose**: Comprehensive drive analysis and file categorization

**Key Functions**:
- `ScanDrive()` - Perform full drive scan
- `ScanDirectory()` - Recursive directory scanning
- `FindLargeFiles()` - Detect large files
- `FindDuplicates()` - MD5-based duplicate detection
- `CategorizeFiles()` - Categorize files by type
- `GetProgress()` - Get current scan progress

**Safety Features**:
- System path detection and protection
- Safety level determination (safe/caution/critical)
- Read-only operations (never deletes)

**File Categories**:
- Old installers (.exe, .msi, .dmg, .pkg, .deb, .rpm)
- Log files (.log)
- Crash dumps (.dmp, .dump, .mdmp)
- Temporary files (.tmp, .temp, .cache)
- Old backups (.bak, .backup)

### Application Bindings (`app.go`)

**Purpose**: Wails bindings connecting frontend to backend

**Exported Methods** (auto-bound to frontend):

**System Monitoring**:
- `GetSystemMetrics()` - Current metrics
- `GetMetricsHistory()` - Historical data
- `GetTopProcesses(limit, sortBy)` - Process list
- `GetDriveInfo()` - Drive information
- `GetPlatformInfo()` - Platform details

**Server Monitoring**:
- `GetAllServersStatus()` - All servers
- `GetServerStatus(name)` - Specific server
- `GetLogs(limit)` - Recent logs
- `AddServer()` - Add new server
- `RemoveServer(name)` - Remove server
- `AddLogEntry()` - Manual log entry

**Drive Scanning**:
- `ScanDrive()` - Start scan with options
- `GetScanProgress()` - Scan progress
- `StopScan()` - Stop current scan

**Utility**:
- `Greet(name)` - Test function

### Main Entry Point (`main.go`)

**Purpose**: Application initialization

**Features**:
- Embeds frontend assets
- Creates app instance
- Configures window (1280x800)
- Sets dark theme background
- Binds app methods

## Frontend Components

### Root Component (`App.svelte`)

**Purpose**: Main application shell with navigation

**Features**:
- Sidebar navigation
- Tab routing (Dashboard, Storage Audit, Logs)
- Active tab highlighting

### Dashboard (`components/Dashboard.svelte`)

**Purpose**: Real-time system monitoring interface

**Features**:
- 4 metric cards (CPU, RAM, Disk I/O, Network)
- Real-time charts (CPU and RAM history)
- Top processes table
- Drive usage display
- System information panel
- Auto-refresh every 2 seconds

**Uses**:
- `LineChart` component for graphs
- Wails bindings: `GetSystemMetrics`, `GetTopProcesses`, `GetDriveInfo`, `GetPlatformInfo`

### Storage Audit (`components/StorageAudit.svelte`)

**Purpose**: Drive analysis and file management interface

**Features**:
- Drive selection dropdown
- Scan configuration
- 4 summary stat cards
- Tabbed interface:
  - **Overview**: Tree map + directory table
  - **Large Files**: Sortable table
  - **Duplicates**: Grouped duplicate files
  - **File Categories**: Organized by type

**Uses**:
- `TreeMap` component for visualization
- Wails bindings: `ScanDrive`, `GetScanProgress`, `GetDriveInfo`

### Logs (`components/Logs.svelte`)

**Purpose**: Log aggregation and server monitoring

**Features**:
- Summary statistics (total, errors, warnings)
- Server status cards
- Log level and source filters
- Real-time log table
- Auto-refresh every 3 seconds

**Uses**:
- Wails bindings: `GetLogs`, `GetAllServersStatus`, `AddLogEntry`

### Line Chart (`components/charts/LineChart.svelte`)

**Purpose**: Reusable real-time line chart

**Props**:
- `data` - Array of data points
- `labels` - Array of labels
- `color` - Line color
- `label` - Dataset label
- `max` - Y-axis maximum

**Features**:
- Smooth animations
- Gradient fill
- Responsive sizing
- Interactive tooltips

**Uses**: Chart.js library

### Tree Map (`components/charts/TreeMap.svelte`)

**Purpose**: Visual directory size representation

**Props**:
- `directories` - Array of directory stats

**Features**:
- Color-coded blocks
- Size-proportional layout
- Hover effects
- Percentage display

### Styles (`style.css`)

**Purpose**: Global application styling

**Features**:
- Dark theme with CSS variables
- Responsive grid system
- Card components
- Table styling
- Button styles
- Badge components
- Progress bars
- Scrollbar customization

**Color Palette**:
- Primary: `#1a1e2e`
- Secondary: `#262b40`
- Accent Blue: `#4a9eff`
- Accent Green: `#50fa7b`
- Accent Red: `#ff5555`
- Accent Yellow: `#f1fa8c`
- Accent Purple: `#bd93f9`

## Configuration Files

### `wails.json`

Wails project configuration:
- Project metadata
- Frontend build commands
- Development server settings
- Asset embedding

### `go.mod`

Go module dependencies:
- Wails v2.7.1
- gopsutil v3.23.11 (system metrics)
- Various indirect dependencies

### `package.json`

Frontend dependencies:
- Svelte 4.2.8
- Vite 5.0.10 (bundler)
- Chart.js 4.4.1 (charts)

### `vite.config.js`

Vite bundler configuration:
- Svelte plugin
- Build output directory
- Dev server port (5173)

### `.gitignore`

Excludes:
- Build artifacts (`build/`, `dist/`)
- Dependencies (`node_modules/`)
- Auto-generated files (`wailsjs/`)
- IDE files
- OS files

## Data Flow

### System Metrics
```
gopsutil → SystemMonitor → App.GetSystemMetrics() → Dashboard.svelte → LineChart
```

### Drive Scan
```
User Input → StorageAudit.svelte → App.ScanDrive() → DriveScanner → ScanResult → StorageAudit
```

### Logs
```
ServerMonitor → App.GetLogs() → Logs.svelte → User Display
```

## Extension Points

### Adding New Backend Features

1. Define data models in `backend/models/models.go`
2. Implement logic in appropriate module
3. Add method to `app.go`
4. Import in frontend from `wailsjs/go/main/App`

### Adding New UI Components

1. Create component in `frontend/src/components/`
2. Import in `App.svelte` or parent component
3. Use Wails bindings for backend communication

### Adding New File Categories

Edit `backend/scanner/drive_scanner.go`:
```go
categories := map[string]*models.FileCategory{
    "newCategory": {
        Category: "New Category",
        Description: "Description here",
        // ...
    },
}
```

## Build Process

1. Frontend assets are built with Vite
2. Assets are embedded in Go binary via `go:embed`
3. Wails bundles everything into single executable
4. Platform-specific installers can be generated

## Performance Considerations

- System metrics: ~1-2% CPU overhead
- Drive scans: O(n) files + O(m) for duplicates
- Memory: ~50-100 MB base + scan results
- Recommended: 4GB RAM minimum

## Security Considerations

- No auto-delete functionality
- System paths are protected
- All operations are read-only
- User confirmation required for any file operations

---

This structure provides a scalable, maintainable codebase for system monitoring and drive analysis.

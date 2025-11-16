# DevDumbieWall - Performance Dashboard & Drive Analyzer

A cross-platform desktop application built with Go and Wails that provides real-time system monitoring and comprehensive drive analysis capabilities.

![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-blue)
![Go](https://img.shields.io/badge/go-1.21+-00ADD8?logo=go)
![Wails](https://img.shields.io/badge/wails-v2.7.1-red)
![Svelte](https://img.shields.io/badge/svelte-4.2.8-ff3e00?logo=svelte)

## Features

### System Monitoring
- **Real-time Metrics**: CPU usage, RAM usage, disk I/O, network traffic, and system uptime
- **Process Monitoring**: View top processes by CPU or memory usage
- **Drive Information**: Monitor all storage drives with usage statistics
- **Historical Charts**: Beautiful, interactive charts showing metrics over time
- **Platform Info**: Detailed system and platform information

### Server/Service Monitoring
- **Custom Server Tracking**: Monitor game servers, web services, and custom applications
- **Log Aggregation**: Collect and display logs from multiple sources
- **Error Detection**: Automatically identify and highlight errors and warnings
- **Status Dashboard**: Real-time status of all monitored services

### Drive Analysis
- **Large File Detection**: Find files consuming significant disk space
- **Duplicate File Finder**: Identify duplicate files and calculate wasted space
- **Smart Categorization**: Automatically categorize files by type
  - Old installers (.exe, .msi, .dmg, .pkg)
  - Log files (.log)
  - Crash dumps (.dmp, .dump)
  - Temporary files (.tmp, .temp, .cache)
  - Old backups (.bak, .backup)
- **Safety Analysis**: Intelligently determine which files are safe to delete
- **System Path Protection**: Critical system directories are flagged and protected
- **Visual Tree Map**: Interactive visualization of directory sizes
- **Detailed Reports**: Comprehensive tables with file information

### User Interface
- **Modern Dark Theme**: Beautiful, eye-friendly interface
- **Responsive Design**: Optimized for desktop use
- **Tabbed Navigation**: Easy access to Dashboard, Storage Audit, and Logs
- **Real-time Updates**: Automatic data refresh every 2-3 seconds
- **Interactive Charts**: Powered by Chart.js for smooth animations

## Architecture

```
DevDumbieWall/
├── backend/
│   ├── models/          # Data structures and types
│   ├── monitor/         # System and server monitoring modules
│   └── scanner/         # Drive scanning and analysis engine
├── frontend/
│   ├── src/
│   │   ├── components/  # Svelte components (Dashboard, StorageAudit, Logs)
│   │   └── charts/      # Reusable chart components
│   └── dist/            # Built frontend assets
├── app.go               # Wails application bindings
├── main.go              # Application entry point
└── wails.json           # Wails configuration
```

## Prerequisites

### Required Software

1. **Go** (version 1.21 or higher)
   ```bash
   # Check version
   go version
   ```
   Download from: https://golang.org/dl/

2. **Node.js** (version 16 or higher) and npm
   ```bash
   # Check versions
   node --version
   npm --version
   ```
   Download from: https://nodejs.org/

3. **Wails CLI** (version 2.7.1 or higher)
   ```bash
   # Install Wails
   go install github.com/wailsapp/wails/v2/cmd/wails@latest

   # Verify installation
   wails doctor
   ```

### Platform-Specific Requirements

#### Windows
- WebView2 runtime (usually pre-installed on Windows 10/11)
- Download from: https://developer.microsoft.com/en-us/microsoft-edge/webview2/

#### Linux
- GTK3 and webkit2gtk libraries
  ```bash
  # Ubuntu/Debian
  sudo apt-get install libgtk-3-dev libwebkit2gtk-4.0-dev

  # Fedora
  sudo dnf install gtk3-devel webkit2gtk3-devel

  # Arch
  sudo pacman -S gtk3 webkit2gtk
  ```

#### macOS
- Xcode Command Line Tools
  ```bash
  xcode-select --install
  ```

## Installation & Setup

### 1. Clone the Repository
```bash
git clone https://github.com/Reaper-RudeWarriorsStudio/DevDumbieWall.git
cd DevDumbieWall
```

### 2. Install Go Dependencies
```bash
go mod download
```

### 3. Install Frontend Dependencies
```bash
cd frontend
npm install
cd ..
```

### 4. Verify Setup
```bash
wails doctor
```

This command checks that all required dependencies are installed correctly.

## Running the Application

### Development Mode

Development mode provides hot-reload for both frontend and backend changes:

```bash
wails dev
```

This will:
- Start the backend Go application
- Launch the Vite dev server for the frontend
- Open the application window
- Enable live reload on file changes

### Production Build

Build a production-ready executable:

```bash
# Build for current platform
wails build

# Build for specific platform
wails build -platform windows/amd64
wails build -platform darwin/universal
wails build -platform linux/amd64
```

The built executable will be in the `build/bin/` directory.

### Build Options

```bash
# Clean build (removes previous builds)
wails build -clean

# Build with UPX compression (smaller binary size)
wails build -upx

# Build without console window (Windows)
wails build -windowsconsole false

# Debug build
wails build -debug
```

## Usage Guide

### Dashboard Tab
- View real-time system metrics (CPU, RAM, Disk I/O, Network)
- Monitor historical data with interactive charts
- See top processes consuming resources
- Check drive usage and capacity
- View detailed system information

### Storage Audit Tab
1. Select a drive from the dropdown
2. Click "Start Scan" to begin analysis
3. Navigate through tabs:
   - **Overview**: Visual tree map and top directories
   - **Large Files**: Files larger than threshold (default 100 MB)
   - **Duplicates**: Groups of duplicate files with wasted space calculations
   - **File Categories**: Organized by type (installers, logs, crash dumps, etc.)

**Note**: The scanner is read-only and never deletes files automatically.

### Logs Tab
- View aggregated logs from all monitored sources
- Filter by log level (Info, Warning, Error, Critical)
- Filter by source (System, servers, services)
- Monitor server/service status in real-time

### Adding Custom Servers to Monitor

Servers can be added programmatically through the backend API. Example:

```go
// In your custom code or config
app.AddServer("My Game Server", "game-server", "game_process", "/path/to/logs/server.log", 27015)
```

Parameters:
- `name`: Display name
- `type`: Server type (game-server, web-service, etc.)
- `processName`: Process name to monitor
- `logPath`: Path to log file
- `port`: Service port

## Configuration

### Scan Options

Modify scan behavior in `StorageAudit.svelte`:

```javascript
let scanOptions = {
  maxDepth: 3,                 // Directory depth to scan
  findLargeFiles: true,        // Enable large file detection
  largeFileSizeMB: 100,        // Minimum size for "large" files
  findDuplicates: true,        // Enable duplicate detection
  duplicateMinSizeMB: 10,      // Minimum size for duplicate checking
};
```

### Update Intervals

Modify refresh rates in component files:

```javascript
// Dashboard.svelte - System metrics
updateInterval = setInterval(loadData, 2000); // 2 seconds

// Logs.svelte - Log updates
updateInterval = setInterval(loadData, 3000); // 3 seconds
```

### Protected System Paths

Critical paths are defined in `backend/scanner/drive_scanner.go`:

```go
criticalPaths := []string{
  "/bin", "/sbin", "/usr", "/lib", "/etc", "/boot",
  "C:\\Windows", "C:\\Program Files",
  "/System", "/Library",
}
```

These paths will be flagged as "critical" and should never be deleted.

## Development

### Project Structure

**Backend (Go)**
- `backend/models/models.go`: All data structures
- `backend/monitor/system_monitor.go`: System metrics collection
- `backend/monitor/server_monitor.go`: Server/service monitoring
- `backend/scanner/drive_scanner.go`: Drive analysis engine
- `app.go`: Wails bindings and application logic
- `main.go`: Application entry point

**Frontend (Svelte)**
- `frontend/src/App.svelte`: Main app component with navigation
- `frontend/src/components/Dashboard.svelte`: System monitoring UI
- `frontend/src/components/StorageAudit.svelte`: Drive analysis UI
- `frontend/src/components/Logs.svelte`: Log viewer UI
- `frontend/src/components/charts/`: Reusable chart components
- `frontend/src/style.css`: Global styles

### Adding New Features

1. **Backend**: Add methods to `app.go` and they'll be automatically bound
2. **Frontend**: Import from `wailsjs/go/main/App.js` (auto-generated)
3. **Models**: Define in `backend/models/models.go`

Example:
```go
// backend/app.go
func (a *App) GetCustomData() (string, error) {
    return "custom data", nil
}
```

```javascript
// frontend component
import { GetCustomData } from '../../wailsjs/go/main/App';
const data = await GetCustomData();
```

### Dependencies

**Go Modules**:
- `github.com/wailsapp/wails/v2`: Wails framework
- `github.com/shirou/gopsutil/v3`: System metrics

**NPM Packages**:
- `svelte`: UI framework
- `chart.js`: Charts and graphs
- `vite`: Build tool

## Troubleshooting

### Wails build fails
```bash
# Clear cache and rebuild
wails build -clean
```

### Frontend not loading
```bash
# Rebuild frontend
cd frontend
npm run build
cd ..
wails dev
```

### Permission errors on Linux/macOS
Some system monitoring features require elevated permissions:
```bash
sudo ./DevDumbieWall
```

### Missing dependencies
```bash
# Re-run doctor to check
wails doctor

# Reinstall dependencies
go mod download
cd frontend && npm install
```

## Performance Notes

- Drive scans can be intensive on large drives (1TB+)
- Use `maxDepth` option to limit scan depth
- Duplicate detection is MD5-based and may take time for large files
- System metrics collection has minimal overhead (~1-2% CPU)

## Security & Safety

- **No Auto-Delete**: The application NEVER deletes files automatically
- **Read-Only Scans**: All drive analysis is non-destructive
- **System Protection**: Critical system paths are identified and flagged
- **User Confirmation**: Any file operations would require explicit user action

## License

This project is provided as-is for educational and development purposes.

## Contributing

Contributions are welcome! Please ensure:
- Code follows Go and Svelte best practices
- New features include appropriate error handling
- UI changes maintain the existing design language

## Support

For issues, questions, or feature requests:
- Open an issue on GitHub
- Check existing issues for solutions
- Run `wails doctor` for diagnostics

## Roadmap

Potential future features:
- [ ] Export scan results to CSV/JSON
- [ ] Scheduled automatic scans
- [ ] Custom file categorization rules
- [ ] Network monitoring details
- [ ] Process management (kill/restart)
- [ ] Docker container monitoring
- [ ] Custom alert thresholds
- [ ] Multi-language support

---

Built with ❤️ using Go, Wails, and Svelte

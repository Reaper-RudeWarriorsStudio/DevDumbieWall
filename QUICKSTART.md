# DevDumbieWall - Quick Start Guide

Get up and running in minutes!

## Prerequisites Check

Before starting, ensure you have:

- [ ] Go 1.21+ installed
- [ ] Node.js 16+ and npm installed
- [ ] Wails CLI installed
- [ ] Platform-specific dependencies (see README.md)

## Quick Installation

### Option 1: Automated Setup (Recommended)

**Linux/macOS:**
```bash
chmod +x build.sh
./build.sh
```

**Windows:**
```cmd
build.bat
```

### Option 2: Manual Setup

```bash
# 1. Install Go dependencies
go mod download

# 2. Install frontend dependencies
cd frontend
npm install
cd ..

# 3. Verify setup
wails doctor
```

## Running the App

### Development Mode (with hot reload)
```bash
wails dev
```

### Production Build
```bash
wails build
```

The executable will be in `build/bin/`

## First Launch

When you first launch the app:

1. **Dashboard Tab** - Shows real-time system metrics automatically
2. **Storage Audit Tab** - Select a drive and click "Start Scan"
3. **Logs Tab** - View system logs and server status

## Quick Tips

- System metrics update every 2 seconds
- Drive scans are read-only and safe
- All file operations require your confirmation
- Use filters in the Logs tab to find specific events

## Troubleshooting

**Build fails?**
```bash
wails build -clean
```

**Frontend not updating?**
```bash
cd frontend
npm run build
cd ..
```

**Permission errors?** (Linux/macOS)
```bash
sudo ./DevDumbieWall
```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Explore the code in `backend/` and `frontend/src/`
- Customize scan options in the Storage Audit settings

## Getting Help

- Check `wails doctor` for dependency issues
- Review error logs in the console
- See README.md for common solutions

---

Enjoy using DevDumbieWall!

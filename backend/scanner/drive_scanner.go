package scanner

import (
	"crypto/md5"
	"devdumbiewall/backend/models"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type DriveScanner struct {
	progress      models.ScanProgress
	progressMutex sync.RWMutex
	stopChan      chan bool
	systemPaths   map[string]bool // Critical system paths
}

func NewDriveScanner() *DriveScanner {
	scanner := &DriveScanner{
		stopChan:    make(chan bool),
		systemPaths: make(map[string]bool),
	}
	scanner.initSystemPaths()
	return scanner
}

// Initialize critical system paths that should never be deleted
func (ds *DriveScanner) initSystemPaths() {
	criticalPaths := []string{
		"/bin", "/sbin", "/usr", "/lib", "/lib64", "/etc", "/boot", "/sys", "/proc", "/dev",
		"C:\\Windows", "C:\\Program Files", "C:\\Program Files (x86)", "C:\\ProgramData",
		"/System", "/Library", "/Applications", "/private",
	}

	for _, path := range criticalPaths {
		ds.systemPaths[strings.ToLower(path)] = true
	}
}

// ScanDrive performs a comprehensive scan of a drive
func (ds *DriveScanner) ScanDrive(drivePath string, options ScanOptions) (*models.ScanResult, error) {
	ds.resetProgress()

	result := &models.ScanResult{
		ScanTime:        time.Now(),
		TopDirectories:  make([]models.DirectoryStats, 0),
		LargeFiles:      make([]models.FileInfo, 0),
		DuplicateGroups: make([]models.DuplicateFileGroup, 0),
		Categories:      make([]models.FileCategory, 0),
	}

	// Get drive info
	driveInfo, err := ds.getDriveInfo(drivePath)
	if err != nil {
		return nil, err
	}
	result.Drive = *driveInfo

	// Scan directory tree
	rootStats, err := ds.scanDirectory(drivePath, options.MaxDepth, 0)
	if err != nil {
		return nil, err
	}

	result.TopDirectories = ds.getTopDirectories(rootStats, 20)
	result.FilesScanned = ds.progress.FilesScanned
	result.DirsScanned = ds.progress.DirsScanned
	result.TotalScannedMB = ds.progress.TotalSizeMB
	result.TotalScannedGB = ds.progress.TotalSizeMB / 1024

	// Find large files
	if options.FindLargeFiles {
		result.LargeFiles = ds.findLargeFiles(rootStats, options.LargeFileSizeMB)
	}

	// Find duplicates
	if options.FindDuplicates {
		result.DuplicateGroups = ds.findDuplicates(drivePath, options.DuplicateMinSizeMB)
	}

	// Categorize files
	result.Categories = ds.categorizeFiles(drivePath)

	ds.markComplete()
	return result, nil
}

// ScanDirectory recursively scans a directory
func (ds *DriveScanner) scanDirectory(path string, maxDepth, currentDepth int) (*models.DirectoryStats, error) {
	select {
	case <-ds.stopChan:
		return nil, fmt.Errorf("scan stopped")
	default:
	}

	if maxDepth > 0 && currentDepth >= maxDepth {
		return nil, nil
	}

	stats := &models.DirectoryStats{
		Path:     path,
		Name:     filepath.Base(path),
		Children: make([]models.DirectoryStats, 0),
	}

	// Check if system directory
	stats.IsSystem = ds.isSystemPath(path)
	stats.SafetyLevel = ds.determineSafetyLevel(path)

	entries, err := os.ReadDir(path)
	if err != nil {
		return stats, nil // Skip directories we can't read
	}

	ds.updateProgress(path, 0, 1, 0)

	for _, entry := range entries {
		fullPath := filepath.Join(path, entry.Name())

		if entry.IsDir() {
			childStats, err := ds.scanDirectory(fullPath, maxDepth, currentDepth+1)
			if err == nil && childStats != nil {
				stats.Children = append(stats.Children, *childStats)
				stats.SizeMB += childStats.SizeMB
				stats.FileCount += childStats.FileCount
				stats.SubDirCount += childStats.SubDirCount + 1
			}
		} else {
			info, err := entry.Info()
			if err == nil {
				sizeMB := float64(info.Size()) / (1024 * 1024)
				stats.SizeMB += sizeMB
				stats.FileCount++
				ds.updateProgress(fullPath, 1, 0, sizeMB)
			}
		}
	}

	stats.SizeGB = stats.SizeMB / 1024
	return stats, nil
}

// FindLargeFiles finds files larger than the specified size
func (ds *DriveScanner) findLargeFiles(stats *models.DirectoryStats, minSizeMB float64) []models.FileInfo {
	var largeFiles []models.FileInfo

	var findLarge func(path string)
	findLarge = func(path string) {
		entries, err := os.ReadDir(path)
		if err != nil {
			return
		}

		for _, entry := range entries {
			fullPath := filepath.Join(path, entry.Name())

			if entry.IsDir() {
				findLarge(fullPath)
			} else {
				info, err := entry.Info()
				if err == nil {
					sizeMB := float64(info.Size()) / (1024 * 1024)
					if sizeMB >= minSizeMB {
						largeFiles = append(largeFiles, models.FileInfo{
							Path:         fullPath,
							Name:         entry.Name(),
							SizeMB:       sizeMB,
							SizeGB:       sizeMB / 1024,
							ModifiedTime: info.ModTime(),
							IsDirectory:  false,
							Extension:    filepath.Ext(entry.Name()),
						})
					}
				}
			}
		}
	}

	findLarge(stats.Path)

	// Sort by size (descending)
	for i := 0; i < len(largeFiles)-1; i++ {
		for j := i + 1; j < len(largeFiles); j++ {
			if largeFiles[i].SizeMB < largeFiles[j].SizeMB {
				largeFiles[i], largeFiles[j] = largeFiles[j], largeFiles[i]
			}
		}
	}

	// Return top 100
	if len(largeFiles) > 100 {
		return largeFiles[:100]
	}
	return largeFiles
}

// FindDuplicates finds duplicate files based on MD5 hash
func (ds *DriveScanner) findDuplicates(path string, minSizeMB float64) []models.DuplicateFileGroup {
	fileHashes := make(map[string][]models.FileInfo)

	var scanForDuplicates func(dir string)
	scanForDuplicates = func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}

		for _, entry := range entries {
			fullPath := filepath.Join(dir, entry.Name())

			if entry.IsDir() {
				scanForDuplicates(fullPath)
			} else {
				info, err := entry.Info()
				if err == nil {
					sizeMB := float64(info.Size()) / (1024 * 1024)
					if sizeMB >= minSizeMB {
						hash, err := ds.hashFile(fullPath)
						if err == nil {
							fileInfo := models.FileInfo{
								Path:         fullPath,
								Name:         entry.Name(),
								SizeMB:       sizeMB,
								SizeGB:       sizeMB / 1024,
								ModifiedTime: info.ModTime(),
								IsDirectory:  false,
								Extension:    filepath.Ext(entry.Name()),
							}
							fileHashes[hash] = append(fileHashes[hash], fileInfo)
						}
					}
				}
			}
		}
	}

	scanForDuplicates(path)

	// Build duplicate groups
	var duplicateGroups []models.DuplicateFileGroup
	for hash, files := range fileHashes {
		if len(files) > 1 {
			var totalSize float64
			for _, file := range files {
				totalSize += file.SizeMB
			}
			wastedSpace := totalSize - files[0].SizeMB

			duplicateGroups = append(duplicateGroups, models.DuplicateFileGroup{
				Hash:          hash,
				Files:         files,
				TotalSizeMB:   totalSize,
				WastedSpaceMB: wastedSpace,
				Count:         len(files),
			})
		}
	}

	return duplicateGroups
}

// CategorizeFiles categorizes files into predefined categories
func (ds *DriveScanner) categorizeFiles(path string) []models.FileCategory {
	categories := map[string]*models.FileCategory{
		"installers": {
			Category:     "Old Installers",
			Description:  "Installation files that may no longer be needed",
			Files:        make([]models.FileInfo, 0),
			SafeToDelete: true,
			RiskLevel:    "safe",
		},
		"logs": {
			Category:     "Log Files",
			Description:  "Old log files taking up space",
			Files:        make([]models.FileInfo, 0),
			SafeToDelete: true,
			RiskLevel:    "safe",
		},
		"crashDumps": {
			Category:     "Crash Dumps",
			Description:  "Crash dump files from application crashes",
			Files:        make([]models.FileInfo, 0),
			SafeToDelete: true,
			RiskLevel:    "safe",
		},
		"tempFiles": {
			Category:     "Temporary Files",
			Description:  "Temporary files left by applications",
			Files:        make([]models.FileInfo, 0),
			SafeToDelete: true,
			RiskLevel:    "safe",
		},
		"oldBackups": {
			Category:     "Old Backups",
			Description:  "Backup files older than 6 months",
			Files:        make([]models.FileInfo, 0),
			SafeToDelete: false,
			RiskLevel:    "caution",
		},
	}

	installerExts := []string{".exe", ".msi", ".dmg", ".pkg", ".deb", ".rpm"}
	logExts := []string{".log", ".log.1", ".log.old"}
	dumpExts := []string{".dmp", ".dump", ".mdmp"}
	tempExts := []string{".tmp", ".temp", ".cache"}
	backupExts := []string{".bak", ".backup", ".old"}

	var categorize func(dir string)
	categorize = func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}

		for _, entry := range entries {
			fullPath := filepath.Join(dir, entry.Name())

			if entry.IsDir() {
				categorize(fullPath)
			} else {
				info, err := entry.Info()
				if err != nil {
					continue
				}

				ext := strings.ToLower(filepath.Ext(entry.Name()))
				sizeMB := float64(info.Size()) / (1024 * 1024)

				fileInfo := models.FileInfo{
					Path:         fullPath,
					Name:         entry.Name(),
					SizeMB:       sizeMB,
					SizeGB:       sizeMB / 1024,
					ModifiedTime: info.ModTime(),
					IsDirectory:  false,
					Extension:    ext,
				}

				if contains(installerExts, ext) {
					categories["installers"].Files = append(categories["installers"].Files, fileInfo)
					categories["installers"].TotalSizeMB += sizeMB
				} else if contains(logExts, ext) {
					categories["logs"].Files = append(categories["logs"].Files, fileInfo)
					categories["logs"].TotalSizeMB += sizeMB
				} else if contains(dumpExts, ext) {
					categories["crashDumps"].Files = append(categories["crashDumps"].Files, fileInfo)
					categories["crashDumps"].TotalSizeMB += sizeMB
				} else if contains(tempExts, ext) {
					categories["tempFiles"].Files = append(categories["tempFiles"].Files, fileInfo)
					categories["tempFiles"].TotalSizeMB += sizeMB
				} else if contains(backupExts, ext) {
					if time.Since(info.ModTime()) > 180*24*time.Hour { // 6 months
						categories["oldBackups"].Files = append(categories["oldBackups"].Files, fileInfo)
						categories["oldBackups"].TotalSizeMB += sizeMB
					}
				}
			}
		}
	}

	categorize(path)

	// Convert map to slice
	var result []models.FileCategory
	for _, cat := range categories {
		if len(cat.Files) > 0 {
			cat.TotalSizeGB = cat.TotalSizeMB / 1024
			result = append(result, *cat)
		}
	}

	return result
}

// Helper functions

func (ds *DriveScanner) getDriveInfo(path string) (*models.DriveInfo, error) {
	// This would integrate with the system monitor to get drive info
	// For now, return a placeholder
	return &models.DriveInfo{
		Path: path,
	}, nil
}

func (ds *DriveScanner) getTopDirectories(stats *models.DirectoryStats, limit int) []models.DirectoryStats {
	var allDirs []models.DirectoryStats

	var collect func(s *models.DirectoryStats)
	collect = func(s *models.DirectoryStats) {
		allDirs = append(allDirs, *s)
		for _, child := range s.Children {
			collect(&child)
		}
	}

	collect(stats)

	// Sort by size
	for i := 0; i < len(allDirs)-1; i++ {
		for j := i + 1; j < len(allDirs); j++ {
			if allDirs[i].SizeMB < allDirs[j].SizeMB {
				allDirs[i], allDirs[j] = allDirs[j], allDirs[i]
			}
		}
	}

	if len(allDirs) > limit {
		return allDirs[:limit]
	}
	return allDirs
}

func (ds *DriveScanner) hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func (ds *DriveScanner) isSystemPath(path string) bool {
	lowerPath := strings.ToLower(path)
	for sysPath := range ds.systemPaths {
		if strings.HasPrefix(lowerPath, sysPath) {
			return true
		}
	}
	return false
}

func (ds *DriveScanner) determineSafetyLevel(path string) string {
	if ds.isSystemPath(path) {
		return "critical"
	}

	lowerPath := strings.ToLower(path)
	if strings.Contains(lowerPath, "temp") ||
		strings.Contains(lowerPath, "cache") ||
		strings.Contains(lowerPath, "log") {
		return "safe"
	}

	return "caution"
}

func (ds *DriveScanner) updateProgress(path string, files, dirs int, sizeMB float64) {
	ds.progressMutex.Lock()
	defer ds.progressMutex.Unlock()

	ds.progress.CurrentPath = path
	ds.progress.FilesScanned += files
	ds.progress.DirsScanned += dirs
	ds.progress.TotalSizeMB += sizeMB
}

func (ds *DriveScanner) resetProgress() {
	ds.progressMutex.Lock()
	defer ds.progressMutex.Unlock()

	ds.progress = models.ScanProgress{
		IsComplete: false,
	}
}

func (ds *DriveScanner) markComplete() {
	ds.progressMutex.Lock()
	defer ds.progressMutex.Unlock()

	ds.progress.IsComplete = true
	ds.progress.Percentage = 100
}

func (ds *DriveScanner) GetProgress() models.ScanProgress {
	ds.progressMutex.RLock()
	defer ds.progressMutex.RUnlock()
	return ds.progress
}

func (ds *DriveScanner) Stop() {
	close(ds.stopChan)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// ScanOptions defines options for scanning
type ScanOptions struct {
	MaxDepth           int
	FindLargeFiles     bool
	LargeFileSizeMB    float64
	FindDuplicates     bool
	DuplicateMinSizeMB float64
}

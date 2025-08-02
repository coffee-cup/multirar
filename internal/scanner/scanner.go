package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jr/multirar/internal"
)

// ScanForArchives recursively scans a directory for multipart RAR archives
func ScanForArchives(directory string) ([]*internal.Archive, error) {
	var archives []*internal.Archive
	processedDirs := make(map[string]bool)

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip if not a .rar file
		if info.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".rar") {
			return nil
		}

		dir := filepath.Dir(path)
		
		// Skip if we've already processed this directory
		if processedDirs[dir] {
			return nil
		}

		// Try to detect multipart archive
		archive, err := detectMultipartArchive(path)
		if err != nil {
			// Log warning but continue scanning
			fmt.Printf("Warning: Error detecting archive %s: %v\n", path, err)
			return nil
		}

		if archive != nil {
			archives = append(archives, archive)
			processedDirs[dir] = true
		}

		return nil
	})

	return archives, err
}

// detectMultipartArchive checks if a .rar file is part of a multipart archive
func detectMultipartArchive(rarFile string) (*internal.Archive, error) {
	dir := filepath.Dir(rarFile)
	baseName := strings.TrimSuffix(filepath.Base(rarFile), ".rar")

	// Read directory entries
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	// Find all .r00, .r01, etc. parts
	var partFiles []string
	partRegex := regexp.MustCompile(fmt.Sprintf(`^%s\.r\d{2,}$`, regexp.QuoteMeta(baseName)))

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if partRegex.MatchString(name) {
			partFiles = append(partFiles, filepath.Join(dir, name))
		}
	}

	// No multipart files found
	if len(partFiles) == 0 {
		return nil, nil
	}

	// Sort parts numerically
	sort.Slice(partFiles, func(i, j int) bool {
		// Extract numbers from .r00, .r01, etc.
		getNum := func(file string) int {
			base := filepath.Base(file)
			matches := regexp.MustCompile(`\.r(\d+)$`).FindStringSubmatch(base)
			if len(matches) > 1 {
				num, _ := strconv.Atoi(matches[1])
				return num
			}
			return -1
		}
		return getNum(partFiles[i]) < getNum(partFiles[j])
	})

	// Calculate total size
	var totalSize int64
	
	// Main .rar file
	if info, err := os.Stat(rarFile); err == nil {
		totalSize += info.Size()
	}

	// Part files
	for _, partFile := range partFiles {
		if info, err := os.Stat(partFile); err == nil {
			totalSize += info.Size()
		}
	}

	return &internal.Archive{
		Name:      baseName,
		BasePath:  dir,
		MainFile:  rarFile,
		PartFiles: partFiles,
		TotalSize: totalSize,
	}, nil
}
package internal

import "time"

// Archive represents a multipart RAR archive
type Archive struct {
	Name      string   // Base name without extension
	BasePath  string   // Directory containing the archive
	MainFile  string   // Path to main .rar file
	PartFiles []string // Paths to .r00, .r01, etc.
	TotalSize int64    // Total size in bytes
}

// ExtractionResult represents the result of extracting a single archive
type ExtractionResult struct {
	Archive        *Archive
	Success        bool
	ExtractedFiles []string
	Error          error
	Duration       time.Duration
}

// ExtractionProgress represents the current progress of extraction
type ExtractionProgress struct {
	CurrentArchive   string
	CurrentFile      string
	Percentage       float64
	BytesExtracted   int64
	TotalBytes       int64
	CurrentIndex     int
	TotalArchives    int
}

// Config holds the configuration for the extraction process
type Config struct {
	Directory    string
	MaxParallel  int
	Verbose      bool
	DryRun       bool
}
package extractor

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jr/multirar/internal"
)

// Extractor handles parallel extraction of RAR archives
type Extractor struct {
	maxWorkers int
	progress   chan<- internal.ExtractionProgress
}

// New creates a new Extractor with the specified number of workers
func New(maxWorkers int, progress chan<- internal.ExtractionProgress) *Extractor {
	if maxWorkers < 1 {
		maxWorkers = 1
	}
	return &Extractor{
		maxWorkers: maxWorkers,
		progress:   progress,
	}
}

// ExtractArchives extracts multiple archives in parallel
func (e *Extractor) ExtractArchives(ctx context.Context, archives []*internal.Archive) []*internal.ExtractionResult {
	var wg sync.WaitGroup
	results := make([]*internal.ExtractionResult, len(archives))
	jobs := make(chan struct {
		archive *internal.Archive
		index   int
	}, len(archives))

	// Start workers
	for i := 0; i < e.maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				select {
				case <-ctx.Done():
					results[job.index] = &internal.ExtractionResult{
						Archive: job.archive,
						Success: false,
						Error:   ctx.Err(),
					}
				default:
					results[job.index] = e.extractSingleArchive(ctx, job.archive, job.index, len(archives))
				}
			}
		}()
	}

	// Queue jobs
	for i, archive := range archives {
		jobs <- struct {
			archive *internal.Archive
			index   int
		}{archive, i}
	}
	close(jobs)

	wg.Wait()
	return results
}

// extractSingleArchive extracts a single archive using the unrar command
func (e *Extractor) extractSingleArchive(ctx context.Context, archive *internal.Archive, index, total int) *internal.ExtractionResult {
	start := time.Now()
	targetDir := filepath.Dir(archive.BasePath)

	// Update progress
	if e.progress != nil {
		e.progress <- internal.ExtractionProgress{
			CurrentArchive: archive.Name,
			CurrentIndex:   index + 1,
			TotalArchives:  total,
			Percentage:     float64(index) / float64(total) * 100,
		}
	}

	// Check if unar is available
	if _, err := exec.LookPath("unar"); err != nil {
		return &internal.ExtractionResult{
			Archive:  archive,
			Success:  false,
			Error:    fmt.Errorf("unar command not found: %w", err),
			Duration: time.Since(start),
		}
	}

	// Build unar command
	// -output-directory (-o): specify output directory
	// -force-overwrite (-f): overwrite existing files
	// -no-directory (-D): don't create containing directory
	cmd := exec.CommandContext(ctx, "unar", "-o", targetDir, "-f", "-D", archive.MainFile)

	// Capture output for error messages
	output, err := cmd.CombinedOutput()

	if err != nil {
		// Check for common error patterns in unar output
		outputStr := string(output)
		var extractErr error

		if strings.Contains(outputStr, "password") || strings.Contains(outputStr, "encrypted") || strings.Contains(outputStr, "Wrong password") {
			extractErr = fmt.Errorf("archive is password protected")
		} else if strings.Contains(outputStr, "corrupted") || strings.Contains(outputStr, "damaged") || strings.Contains(outputStr, "invalid") {
			extractErr = fmt.Errorf("archive is corrupted")
		} else if ctx.Err() != nil {
			extractErr = fmt.Errorf("extraction cancelled")
		} else {
			extractErr = fmt.Errorf("extraction failed: %w\nOutput: %s", err, outputStr)
		}

		return &internal.ExtractionResult{
			Archive:  archive,
			Success:  false,
			Error:    extractErr,
			Duration: time.Since(start),
		}
	}

	// Parse output to get extracted files
	var extractedFiles []string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		// unar output format: "  filename.ext  (xxxxx bytes)... OK." or just the filename
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "Checking") && !strings.HasPrefix(line, "Creating") {
			// Remove size info if present: "filename (12345 bytes)... OK."
			if idx := strings.Index(line, " ("); idx > 0 {
				filename := line[:idx]
				extractedFiles = append(extractedFiles, filepath.Join(targetDir, filename))
			} else if !strings.Contains(line, "Archive:") && !strings.Contains(line, "...") {
				// Simple filename
				extractedFiles = append(extractedFiles, filepath.Join(targetDir, line))
			}
		}
	}

	return &internal.ExtractionResult{
		Archive:        archive,
		Success:        true,
		ExtractedFiles: extractedFiles,
		Duration:       time.Since(start),
	}
}

// ExtractArchivesSequential extracts archives one by one (for dry run or debugging)
func (e *Extractor) ExtractArchivesSequential(ctx context.Context, archives []*internal.Archive) []*internal.ExtractionResult {
	results := make([]*internal.ExtractionResult, len(archives))

	for i, archive := range archives {
		select {
		case <-ctx.Done():
			results[i] = &internal.ExtractionResult{
				Archive: archive,
				Success: false,
				Error:   ctx.Err(),
			}
		default:
			results[i] = e.extractSingleArchive(ctx, archive, i, len(archives))
		}
	}

	return results
}

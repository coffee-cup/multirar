package progress

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jr/multirar/internal"
)

// Reporter handles progress reporting and summary statistics
type Reporter struct {
	mu               sync.Mutex
	startTime        time.Time
	totalArchives    int
	completedCount   int
	failedCount      int
	results          []*internal.ExtractionResult
	currentProgress  internal.ExtractionProgress
	totalBytesExtracted int64
}

// New creates a new progress reporter
func New() *Reporter {
	return &Reporter{
		startTime: time.Now(),
		results:   make([]*internal.ExtractionResult, 0),
	}
}

// Start initializes the progress reporter with the total number of archives
func (r *Reporter) Start(totalArchives int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.totalArchives = totalArchives
	r.startTime = time.Now()
	fmt.Printf("Found %d multipart RAR archives\n\n", totalArchives)
}

// Update updates the current progress
func (r *Reporter) Update(progress internal.ExtractionProgress) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.currentProgress = progress
	r.displayProgress()
}

// Complete records a completed extraction
func (r *Reporter) Complete(result *internal.ExtractionResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.results = append(r.results, result)
	
	if result.Success {
		r.completedCount++
		r.totalBytesExtracted += result.Archive.TotalSize
		fmt.Printf("✓ %s (%.2fs)\n", result.Archive.Name, result.Duration.Seconds())
	} else {
		r.failedCount++
		fmt.Printf("✗ %s: %v\n", result.Archive.Name, result.Error)
	}

	// Update overall progress
	completed := r.completedCount + r.failedCount
	r.currentProgress.Percentage = float64(completed) / float64(r.totalArchives) * 100
	r.currentProgress.CurrentIndex = completed
}

// ShowSummary displays the final summary
func (r *Reporter) ShowSummary() {
	r.mu.Lock()
	defer r.mu.Unlock()

	totalDuration := time.Since(r.startTime)

	fmt.Printf("\nSummary:\n")
	fmt.Printf("✓ Successfully extracted: %d archives\n", r.completedCount)
	
	if r.failedCount > 0 {
		fmt.Printf("✗ Failed: %d archive%s\n", r.failedCount, plural(r.failedCount))
		
		// Show failed archives
		for _, result := range r.results {
			if !result.Success {
				fmt.Printf("  - %s: %s\n", result.Archive.Name, result.Error.Error())
			}
		}
	}

	fmt.Printf("\nTotal size extracted: %.2f GB\n", float64(r.totalBytesExtracted)/(1024*1024*1024))
	fmt.Printf("Time elapsed: %s\n", formatDuration(totalDuration))
	
	if r.completedCount > 0 && totalDuration > 0 {
		avgSpeed := float64(r.totalBytesExtracted) / totalDuration.Seconds() / (1024 * 1024)
		fmt.Printf("Average speed: %.2f MB/s\n", avgSpeed)
	}
}

// displayProgress shows the current extraction progress
func (r *Reporter) displayProgress() {
	if r.totalArchives == 0 {
		return
	}

	percentage := r.currentProgress.Percentage
	progressBar := createProgressBar(percentage)
	
	status := fmt.Sprintf("Extracting archives... %s %d/%d [%.1f%%]",
		progressBar,
		r.currentProgress.CurrentIndex,
		r.totalArchives,
		percentage)

	if r.currentProgress.CurrentArchive != "" {
		status += fmt.Sprintf(" • %s", r.currentProgress.CurrentArchive)
	}

	// Clear line and print status
	fmt.Printf("\r%s", strings.Repeat(" ", 120)) // Clear line
	fmt.Printf("\r%s", status)
	
	if percentage >= 100 {
		fmt.Println() // New line when complete
	}
}

// createProgressBar creates a visual progress bar
func createProgressBar(percentage float64) string {
	const barWidth = 25
	filled := int(percentage / 100 * barWidth)
	empty := barWidth - filled
	
	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
	return bar
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	
	if minutes < 60 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	
	hours := minutes / 60
	minutes = minutes % 60
	return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
}

// plural returns "s" if count != 1
func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}

// GetStats returns current statistics
func (r *Reporter) GetStats() (completed, failed, total int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.completedCount, r.failedCount, r.totalArchives
}
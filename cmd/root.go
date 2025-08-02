package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/jr/multirar/internal"
	"github.com/jr/multirar/internal/extractor"
	"github.com/jr/multirar/internal/progress"
	"github.com/jr/multirar/internal/scanner"
)

var (
	maxParallel int
	verbose     bool
	dryRun      bool
)

var rootCmd = &cobra.Command{
	Use:   "multirar <directory>",
	Short: "Extract multipart RAR archives from subdirectories",
	Long: `A high-performance CLI tool for extracting multipart RAR archives.

This tool scans a directory recursively for multipart RAR archives
(main .rar file with .r00, .r01, etc. parts) and extracts them in parallel.`,
	Args: cobra.ExactArgs(1),
	RunE: runExtraction,
}

func init() {
	rootCmd.Flags().IntVarP(&maxParallel, "max-parallel", "p", 3, "Maximum number of parallel extractions")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be extracted without extracting")
}

func Execute() error {
	return rootCmd.Execute()
}

func runExtraction(cmd *cobra.Command, args []string) error {
	directory, err := filepath.Abs(args[0])
	if err != nil {
		return fmt.Errorf("invalid directory path: %w", err)
	}

	// Validate directory exists and is readable
	if _, err := os.Stat(directory); os.IsNotExist(err) {
		return fmt.Errorf("directory does not exist: %s", directory)
	}

	config := &internal.Config{
		Directory:   directory,
		MaxParallel: maxParallel,
		Verbose:     verbose,
		DryRun:      dryRun,
	}

	return extractArchives(config)
}

func extractArchives(config *internal.Config) error {
	fmt.Printf("Scanning directory: %s\n", config.Directory)

	// Scan for archives
	archives, err := scanner.ScanForArchives(config.Directory)
	if err != nil {
		return fmt.Errorf("failed to scan directory: %w", err)
	}

	if len(archives) == 0 {
		fmt.Println("No multipart RAR archives found.")
		return nil
	}

	// Handle dry run
	if config.DryRun {
		fmt.Printf("Found %d multipart RAR archives:\n", len(archives))
		for _, archive := range archives {
			sizeGB := float64(archive.TotalSize) / (1024 * 1024 * 1024)
			fmt.Printf("  - %s (%.2f GB)\n", archive.Name, sizeGB)
		}
		fmt.Println("\nDry run mode - no files were extracted.")
		return nil
	}

	// Set up progress reporting
	reporter := progress.New()
	reporter.Start(len(archives))

	// Set up progress channel
	progressChan := make(chan internal.ExtractionProgress, 100)
	resultChan := make(chan *internal.ExtractionResult, len(archives))

	// Set up context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n\nReceived interrupt signal. Gracefully shutting down...")
		cancel()
	}()

	// Start progress monitoring
	go func() {
		defer close(resultChan)
		for prog := range progressChan {
			reporter.Update(prog)
		}
	}()

	// Start extraction
	ext := extractor.New(config.MaxParallel, progressChan)
	
	go func() {
		results := ext.ExtractArchives(ctx, archives)
		for _, result := range results {
			resultChan <- result
		}
		close(progressChan)
	}()

	// Collect results
	for result := range resultChan {
		reporter.Complete(result)
	}

	// Show final summary
	reporter.ShowSummary()

	return nil
}
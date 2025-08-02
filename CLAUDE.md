# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Multirar is a Go-based CLI tool for extracting multipart RAR archives. It scans directories recursively, detects multipart archives (`.rar` with `.r00`, `.r01`, etc.), and extracts them in parallel using goroutines.

## Commands

```bash
# Build the application
go build -o multirar

# Run the CLI tool
./multirar /path/to/directory

# Run with options
./multirar /path/to/directory --max-parallel 5 --dry-run

# Test compilation
go build

# Format code
go fmt ./...

# Run tests (when available)
go test ./...
```

## Architecture

The codebase follows Go's standard project layout with clear separation of concerns:

- **Entry Point**: `main.go` initializes the CLI using Cobra
- **CLI Layer**: `cmd/root.go` handles argument parsing, validation, signal handling, and orchestrates the extraction process
- **Scanner Module**: `internal/scanner/scanner.go` recursively scans directories and detects multipart RAR archives using regex pattern matching
- **Extractor Module**: `internal/extractor/extractor.go` manages parallel extraction using worker pool pattern with goroutines and channels
- **Progress Reporter**: `internal/progress/progress.go` provides real-time feedback with concurrent-safe progress updates
- **Type Definitions**: `internal/types.go` contains all Go structs and interfaces

## Key Implementation Details

- **Multipart Detection**: Archives are identified by finding `.rar` files with corresponding `.r00`, `.r01` parts in the same directory using regex
- **Parallel Processing**: Uses worker pool pattern with goroutines and channels for true concurrent extraction (default: 3 workers)
- **Error Handling**: Password-protected and corrupted archives are gracefully handled by parsing `unar` command output
- **Output Location**: Files are extracted to the parent directory of where the subdirectories are located
- **Signal Handling**: Proper SIGINT/SIGTERM handling with context cancellation for graceful shutdown
- **External Dependency**: Uses system `unar` command (from The Unarchiver) via `exec.Command` for actual extraction

## Go Project Structure

- **cmd/**: Command-line interface and application entry points
- **internal/**: Private application and library code
- **main.go**: Application entry point
- **go.mod**: Module dependencies and Go version

## Dependencies

- `github.com/spf13/cobra`: CLI framework for command-line interface
- Standard library only for core functionality (no external extraction libraries)
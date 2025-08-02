# multirar

A high-performance CLI tool for extracting multipart RAR archives from subdirectories, written in Go.

## Features

- Automatically detects multipart RAR archives (`.rar` with `.r00`, `.r01`, etc.)
- True parallel extraction using Go goroutines - no blocking event loop issues
- Real-time progress reporting with graceful Ctrl+C handling
- Handles password-protected and corrupted archives gracefully
- Dry-run mode for previewing operations
- Fast native binary with no runtime dependencies

## Installation

### From Source
```bash
git clone <repository>
cd multirar
go build -o multirar
```

### Prerequisites
- Go 1.21 or higher
- `unar` command-line tool installed and available in PATH
  - **macOS**: `brew install unar`
  - **Ubuntu/Debian**: `apt-get install unar`
  - **CentOS/RHEL**: `yum install unar` or `dnf install unar`
  - **Arch Linux**: `pacman -S unarchiver`
  - **Windows**: Download from [The Unarchiver website](https://theunarchiver.com/command-line)

## Usage

```bash
# Basic usage
./multirar /path/to/directory

# With options
./multirar /path/to/directory --max-parallel 5
./multirar /path/to/directory --dry-run
./multirar /path/to/directory --verbose

# Help
./multirar --help
```

## How it works

1. Scans the provided directory recursively for subdirectories
2. Detects multipart RAR archives (main `.rar` file with `.r00`, `.r01`, etc. parts)
3. Extracts all archives in parallel using worker pool pattern to the parent directory
4. Shows real-time progress and provides a summary of successful/failed extractions
5. Supports graceful shutdown with Ctrl+C

## Options

- `-p, --max-parallel int`: Maximum number of parallel extractions (default: 3)
- `-v, --verbose`: Enable verbose output  
- `--dry-run`: Preview what would be extracted without actually extracting

## Requirements

- Go 1.21+ (for building from source)
- `unar` command-line utility (from The Unarchiver)
- Read/write permissions for the target directory

## Why Go?

The original TypeScript/Bun version had issues with:
- Event loop blocking during extraction
- Poor Ctrl+C signal handling
- No true parallelism

This Go rewrite provides:
- True concurrent extraction with goroutines
- Proper signal handling and graceful shutdown
- Better performance with native compilation
- No runtime dependencies

## Troubleshooting

### "unar command not found" Error

If you get an error about `unar` not being found, you need to install The Unarchiver command-line tools:

```bash
# macOS
brew install unar

# Verify installation
which unar
unar --help
```

### Alternative RAR Tools

If `unar` is not available on your system, you could also try:
- `unrar` (requires RARLAB's official unrar)
- Modify the extractor code to use your preferred RAR extraction tool

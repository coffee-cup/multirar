# multirar

A high-performance CLI tool for extracting multipart RAR archives from subdirectories.

## Features

- Automatically detects multipart RAR archives (`.rar` with `.r00`, `.r01`, etc.)
- Parallel extraction for faster processing
- Progress bars and detailed reporting
- Handles password-protected and corrupted archives gracefully
- Dry-run mode for previewing operations

## Installation

```bash
bun install
```

## Usage

```bash
# Basic usage
bun run src/index.ts /path/to/directory

# With options
bun run src/index.ts /path/to/directory --max-parallel 5
bun run src/index.ts /path/to/directory --dry-run
bun run src/index.ts /path/to/directory --verbose

# Help
bun run src/index.ts --help

# Or use npm scripts
bun start /path/to/directory
bun dev /path/to/directory  # with watch mode
```

## How it works

1. Scans the provided directory recursively for subdirectories
2. Detects multipart RAR archives (main `.rar` file with `.r00`, `.r01`, etc. parts)
3. Extracts all archives in parallel to the parent directory
4. Shows progress and provides a summary of successful/failed extractions

## Options

- `-p, --max-parallel <number>`: Maximum number of parallel extractions (default: 3)
- `-v, --verbose`: Enable verbose output
- `--dry-run`: Preview what would be extracted without actually extracting

## Requirements

- Bun runtime v1.0.0 or higher
- Read/write permissions for the target directory

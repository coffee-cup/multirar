# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Multirar is a Bun-based CLI tool for extracting multipart RAR archives. It scans directories recursively, detects multipart archives (`.rar` with `.r00`, `.r01`, etc.), and extracts them in parallel.

## Commands

```bash
# Install dependencies
bun install

# Run the CLI tool
bun run src/index.ts /path/to/directory

# Development with watch mode
bun dev /path/to/directory

# Type checking
bun run check

# Run with options
bun run src/index.ts /path/to/directory --max-parallel 5 --dry-run
```

## Architecture

The codebase follows a modular architecture with clear separation of concerns:

- **Entry Point**: `src/index.ts` initializes the CLI using Commander
- **CLI Layer**: `src/cli.ts` handles argument parsing, validation, and orchestrates the extraction process
- **Scanner Module**: `src/scanner.ts` recursively scans directories and detects multipart RAR archives using pattern matching
- **Extractor Module**: `src/extractor.ts` manages parallel extraction using `p-limit` and the `node-unrar-js` library
- **Progress Reporter**: `src/progress.ts` provides real-time feedback using `ora` spinner and `chalk` for terminal formatting
- **Type Definitions**: `src/types.ts` contains all TypeScript interfaces for type safety

## Key Implementation Details

- **Multipart Detection**: Archives are identified by finding `.rar` files with corresponding `.r00`, `.r01` parts in the same directory
- **Parallel Processing**: Extraction concurrency is controlled via `p-limit` (default: 3 concurrent extractions)
- **Error Handling**: Password-protected and corrupted archives are gracefully skipped with appropriate warnings
- **Output Location**: Files are extracted to the parent directory of where the subdirectories are located, not within the subdirectories themselves

## TypeScript Configuration

The project uses strict TypeScript with:
- `verbatimModuleSyntax`: Requires explicit `type` imports
- `noEmit`: TypeScript is used only for type checking, Bun handles execution
- Module resolution: `bundler` mode for Bun compatibility
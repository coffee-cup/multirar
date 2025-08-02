import { Command } from "commander";
import { resolve } from "path";
import { access, constants } from "fs/promises";
import chalk from "chalk";
import { scanForArchives } from "./scanner";
import { Extractor } from "./extractor";
import { ProgressReporter } from "./progress";
import type { CliOptions, ExtractionSummary } from "./types";

export async function createCli(): Promise<Command> {
  const program = new Command();

  program
    .name("multirar")
    .description("Extract multipart RAR archives from subdirectories")
    .version("1.0.0")
    .argument(
      "<directory>",
      "Directory containing subdirectories with RAR archives"
    )
    .option("-p, --max-parallel <number>", "Maximum parallel extractions", "3")
    .option("-v, --verbose", "Enable verbose output", false)
    .option(
      "--dry-run",
      "Show what would be extracted without extracting",
      false
    )
    .action(async (directory: string, options: any) => {
      const cliOptions: CliOptions = {
        directory: resolve(directory),
        maxParallel: parseInt(options.maxParallel) || 3,
        verbose: options.verbose,
        dryRun: options.dryRun,
      };

      await runExtraction(cliOptions);
    });

  return program;
}

async function runExtraction(options: CliOptions): Promise<void> {
  try {
    await validateDirectory(options.directory);

    console.log(chalk.blue(`Scanning directory: ${options.directory}`));

    const archives = await scanForArchives(options.directory);

    if (archives.length === 0) {
      console.log(chalk.yellow("No multipart RAR archives found."));
      return;
    }

    if (options.dryRun) {
      console.log(
        chalk.cyan(`Found ${archives.length} multipart RAR archives:`)
      );
      archives.forEach((archive) => {
        const sizeGB = archive.totalSize
          ? (archive.totalSize / (1024 * 1024 * 1024)).toFixed(2)
          : "?";
        console.log(chalk.gray(`  - ${archive.name} (${sizeGB} GB)`));
      });
      console.log(chalk.yellow("\nDry run mode - no files were extracted."));
      return;
    }

    const progressReporter = new ProgressReporter();
    const extractor = new Extractor(options.maxParallel);

    progressReporter.startExtraction(archives.length);

    let completedCount = 0;
    const startTime = Date.now();

    // Set up progress callback
    extractor.setProgressCallback((progress) => {
      progressReporter.updateExtractingFile(
        progress.currentArchive,
        progress.currentFile || ""
      );
    });

    // Extract archives and update progress as they complete
    const results = await extractor.extractArchivesWithProgress(
      archives,
      (result) => {
        completedCount++;
        progressReporter.updateProgress(result.archive.name, completedCount);

        if (result.success) {
          progressReporter.reportSuccess(result.archive.name);
        } else {
          progressReporter.reportFailure(
            result.archive.name,
            result.error || "Unknown error"
          );
        }
      }
    );

    const summary: ExtractionSummary = {
      totalArchives: archives.length,
      successful: results.filter((r) => r.success).length,
      failed: results.filter((r) => !r.success).length,
      results,
      totalDuration: Date.now() - startTime,
      totalBytesExtracted: results
        .filter((r) => r.success)
        .reduce((sum, r) => sum + (r.archive.totalSize || 0), 0),
    };

    progressReporter.complete(summary);
  } catch (error: any) {
    console.error(chalk.red(`Error: ${error.message}`));
    process.exit(1);
  }
}

async function validateDirectory(directory: string): Promise<void> {
  try {
    await access(directory, constants.R_OK);
  } catch {
    throw new Error(`Cannot access directory: ${directory}`);
  }
}

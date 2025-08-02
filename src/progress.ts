import ora, { type Ora } from "ora";
import chalk from "chalk";
import type {
  ExtractionProgress,
  ExtractionResult,
  ExtractionSummary,
} from "./types";

export class ProgressReporter {
  private spinner: Ora;
  private startTime: number;
  private currentArchiveIndex: number = 0;
  private totalArchives: number = 0;

  constructor() {
    this.spinner = ora();
    this.startTime = Date.now();
  }

  startExtraction(totalArchives: number) {
    this.totalArchives = totalArchives;
    this.spinner.start(
      chalk.cyan(`Found ${totalArchives} multipart RAR archives\n`)
    );
  }

  updateProgress(archiveName: string, index: number) {
    this.currentArchiveIndex = index;
    const percentage = Math.round((index / this.totalArchives) * 100);
    const progressBar = this.createProgressBar(percentage);

    this.spinner.text = chalk.cyan(
      `Extracting archives...\n${progressBar} ${index}/${this.totalArchives} [${percentage}%] • ${archiveName}`
    );
  }

  updateExtractingFile(archiveName: string, fileName: string) {
    const percentage = Math.round(
      (this.currentArchiveIndex / this.totalArchives) * 100
    );
    const progressBar = this.createProgressBar(percentage);

    this.spinner.text = chalk.cyan(
      `Extracting archives...\n${progressBar} ${this.currentArchiveIndex}/${this.totalArchives} [${percentage}%] • ${archiveName}\n  └─ ${fileName}`
    );
  }

  reportSuccess(archiveName: string) {
    this.spinner.succeed(chalk.green(`✓ ${archiveName}`));
    this.spinner.start();
  }

  reportFailure(archiveName: string, error: string) {
    this.spinner.fail(chalk.red(`✗ ${archiveName}: ${error}`));
    this.spinner.start();
  }

  complete(summary: ExtractionSummary) {
    this.spinner.stop();

    console.log("\n" + chalk.bold("Summary:"));
    console.log(
      chalk.green(`✓ Successfully extracted: ${summary.successful} archives`)
    );

    if (summary.failed > 0) {
      console.log(
        chalk.red(
          `✗ Failed: ${summary.failed} archive${summary.failed > 1 ? "s" : ""}`
        )
      );

      const failedResults = summary.results.filter((r) => !r.success);
      failedResults.forEach((result) => {
        console.log(chalk.red(`  - ${result.archive.name}: ${result.error}`));
      });
    }

    const totalSizeGB = (
      summary.totalBytesExtracted /
      (1024 * 1024 * 1024)
    ).toFixed(2);
    const durationMinutes = Math.floor(summary.totalDuration / 60000);
    const durationSeconds = Math.floor((summary.totalDuration % 60000) / 1000);

    console.log(`\nTotal size extracted: ${totalSizeGB} GB`);
    console.log(`Time elapsed: ${durationMinutes}m ${durationSeconds}s`);
  }

  private createProgressBar(percentage: number): string {
    const filled = Math.floor(percentage / 4);
    const empty = 25 - filled;
    return chalk.green("█".repeat(filled)) + chalk.gray("░".repeat(empty));
  }

  formatBytes(bytes: number): string {
    const sizes = ["B", "KB", "MB", "GB", "TB"];
    if (bytes === 0) return "0 B";
    const i = Math.floor(Math.log(bytes) / Math.log(1024));
    return `${(bytes / Math.pow(1024, i)).toFixed(2)} ${sizes[i]}`;
  }
}

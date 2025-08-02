import { createExtractorFromFile } from "node-unrar-js";
import { join, dirname } from "path";
import { mkdir, access } from "fs/promises";
import { constants } from "fs";
import pLimit from "p-limit";
import type { RarArchive, ExtractionResult, ExtractionProgress } from "./types";

type ProgressCallback = (progress: ExtractionProgress) => void;

export class Extractor {
  private limit: ReturnType<typeof pLimit>;
  private progressCallback?: ProgressCallback;

  constructor(maxParallel: number = 3) {
    this.limit = pLimit(maxParallel);
  }

  setProgressCallback(callback: ProgressCallback) {
    this.progressCallback = callback;
  }

  async extractArchives(archives: RarArchive[]): Promise<ExtractionResult[]> {
    const tasks = archives.map((archive) =>
      this.limit(() => this.extractSingleArchive(archive))
    );

    return Promise.all(tasks);
  }

  async extractArchivesWithProgress(
    archives: RarArchive[],
    onComplete: (result: ExtractionResult) => void
  ): Promise<ExtractionResult[]> {
    const results: ExtractionResult[] = [];

    const tasks = archives.map((archive, index) =>
      this.limit(async () => {
        const result = await this.extractSingleArchive(archive);
        results[index] = result;
        onComplete(result);
        return result;
      })
    );

    await Promise.all(tasks);
    return results;
  }

  private async extractSingleArchive(
    archive: RarArchive
  ): Promise<ExtractionResult> {
    const startTime = Date.now();
    const targetDir = dirname(archive.basePath);

    try {
      await this.ensureDirectoryExists(targetDir);

      const extractedFiles: string[] = [];

      try {
        const extractor = await createExtractorFromFile({
          filepath: archive.mainFile,
          targetPath: targetDir,
        });

        const extractedList = extractor.extract();
        const files = [...extractedList.files];

        for (const file of files) {
          if (!file.extraction) continue;

          const filePath = join(targetDir, file.fileHeader.name);
          extractedFiles.push(filePath);

          if (this.progressCallback) {
            this.progressCallback({
              currentArchive: archive.name,
              currentFile: file.fileHeader.name,
              percentage: 0,
              bytesExtracted: 0,
              totalBytes: archive.totalSize || 0,
            });
          }
        }

        return {
          archive,
          success: true,
          extractedFiles,
          duration: Date.now() - startTime,
        };
      } catch (error: any) {
        if (error.message?.includes("password")) {
          return {
            archive,
            success: false,
            error: "Archive is password protected",
            duration: Date.now() - startTime,
          };
        } else if (error.message?.includes("corrupt")) {
          return {
            archive,
            success: false,
            error: "Archive is corrupted",
            duration: Date.now() - startTime,
          };
        } else {
          throw error;
        }
      }
    } catch (error: any) {
      return {
        archive,
        success: false,
        error: error.message || "Unknown extraction error",
        duration: Date.now() - startTime,
      };
    }
  }

  private async ensureDirectoryExists(dir: string): Promise<void> {
    try {
      await access(dir, constants.W_OK);
    } catch {
      await mkdir(dir, { recursive: true });
    }
  }

  private async fileExists(filepath: string): Promise<boolean> {
    try {
      await access(filepath, constants.F_OK);
      return true;
    } catch {
      return false;
    }
  }
}

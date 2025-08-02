export interface RarArchive {
  name: string;
  basePath: string;
  mainFile: string;
  partFiles: string[];
  totalSize?: number;
}

export interface ExtractionResult {
  archive: RarArchive;
  success: boolean;
  extractedFiles?: string[];
  error?: string;
  duration?: number;
}

export interface ExtractionProgress {
  currentArchive: string;
  currentFile?: string;
  percentage: number;
  bytesExtracted: number;
  totalBytes: number;
}

export interface ExtractionSummary {
  totalArchives: number;
  successful: number;
  failed: number;
  results: ExtractionResult[];
  totalDuration: number;
  totalBytesExtracted: number;
}

export interface CliOptions {
  directory: string;
  maxParallel?: number;
  verbose?: boolean;
  dryRun?: boolean;
}

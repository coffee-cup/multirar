import { readdir, stat } from "fs/promises";
import { join, basename, dirname } from "path";
import type { RarArchive } from "./types";

export async function scanForArchives(
  directory: string
): Promise<RarArchive[]> {
  const archives: RarArchive[] = [];
  const processedDirs = new Set<string>();

  async function scanDirectory(dir: string): Promise<void> {
    const entries = await readdir(dir, { withFileTypes: true });

    for (const entry of entries) {
      const fullPath = join(dir, entry.name);

      if (entry.isDirectory()) {
        await scanDirectory(fullPath);
      } else if (entry.isFile() && entry.name.endsWith(".rar")) {
        const archiveDir = dirname(fullPath);

        if (processedDirs.has(archiveDir)) {
          continue;
        }

        const archive = await detectMultipartArchive(fullPath);
        if (archive) {
          archives.push(archive);
          processedDirs.add(archiveDir);
        }
      }
    }
  }

  await scanDirectory(directory);
  return archives;
}

async function detectMultipartArchive(
  rarFile: string
): Promise<RarArchive | null> {
  const dir = dirname(rarFile);
  const baseName = basename(rarFile, ".rar");

  const entries = await readdir(dir);

  const partFiles = entries
    .filter((entry) => {
      const partRegex = new RegExp(`^${escapeRegExp(baseName)}\\.r\\d{2,}$`);
      return partRegex.test(entry);
    })
    .sort((a, b) => {
      const numA = parseInt(a.match(/\.r(\d+)$/)?.[1] || "0");
      const numB = parseInt(b.match(/\.r(\d+)$/)?.[1] || "0");
      return numA - numB;
    });

  if (partFiles.length === 0) {
    return null;
  }

  let totalSize = 0;
  try {
    const mainStats = await stat(rarFile);
    totalSize += mainStats.size;

    for (const partFile of partFiles) {
      const partStats = await stat(join(dir, partFile));
      totalSize += partStats.size;
    }
  } catch (error) {
    console.warn(`Warning: Could not calculate total size for ${baseName}`);
  }

  return {
    name: baseName,
    basePath: dir,
    mainFile: rarFile,
    partFiles: partFiles.map((f) => join(dir, f)),
    totalSize,
  };
}

function escapeRegExp(string: string): string {
  return string.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

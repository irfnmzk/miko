import { parsePatchFiles, type FileDiffMetadata } from "@pierre/diffs";

export type RenderablePatch =
  | { kind: "files"; files: FileDiffMetadata[] }
  | { kind: "raw"; text: string; reason: string };

export interface DiffFileEntry {
  fileDiff: FileDiffMetadata;
  filePath: string;
  fileKey: string;
  fileVersion: number;
}

export interface DiffLineStat {
  additions: number;
  deletions: number;
}

const fnvOffsetBasis = 0x811c9dc5;
const fnvPrime = 0x01000193;

export function fnv1a32(input: string): number {
  let hash = fnvOffsetBasis;
  for (let index = 0; index < input.length; index += 1) {
    hash ^= input.charCodeAt(index);
    hash = Math.imul(hash, fnvPrime) >>> 0;
  }
  return hash >>> 0;
}

function patchCacheKey(patch: string, scope: string): string {
  return `${scope}:${patch.length}:${fnv1a32(patch).toString(36)}`;
}

function compactPartialHunkOffsets(file: FileDiffMetadata): FileDiffMetadata {
  if (!file.isPartial) return file;
  let splitLineStart = 0;
  let unifiedLineStart = 0;
  const hunks = file.hunks.map((hunk) => {
    const compactHunk = { ...hunk, splitLineStart, unifiedLineStart };
    splitLineStart += hunk.splitLineCount;
    unifiedLineStart += hunk.unifiedLineCount;
    return compactHunk;
  });
  return {
    ...file,
    hunks,
    splitLineCount: splitLineStart,
    unifiedLineCount: unifiedLineStart,
    ...(file.cacheKey ? { cacheKey: `${file.cacheKey}:compact-partial` } : {}),
  };
}

function rawPatch(text: string, reason: string): RenderablePatch {
  return { kind: "raw", text, reason };
}

export function renderablePatch(patch: string, cacheScope: string): RenderablePatch | null {
  if (patch.trim().length === 0) return null;
  try {
    const parsed = parsePatchFiles(patch, { cacheKeyPrefix: patchCacheKey(patch, cacheScope) });
    const files = parsed.flatMap((entry) => entry.files).map(compactPartialHunkOffsets);
    if (files.length > 0) return { kind: "files", files };
    return rawPatch(patch, "Unsupported diff format. Showing raw patch.");
  } catch {
    return rawPatch(patch, "Failed to parse patch. Showing raw patch.");
  }
}

export function fileDiffPath(fileDiff: FileDiffMetadata): string {
  return fileDiff.name ?? fileDiff.prevName ?? "";
}

function fileDiffPreviousPath(fileDiff: FileDiffMetadata): string {
  return fileDiff.prevName ?? fileDiff.name ?? "";
}

function fileDiffIdentityKey(fileDiff: FileDiffMetadata): string {
  return `${fileDiffPreviousPath(fileDiff)}\u0000${fileDiffPath(fileDiff)}\u0000${fileDiff.type}`;
}

function fileDiffContentVersion(fileDiff: FileDiffMetadata): number {
  const hunkSpecs = fileDiff.hunks.map((hunk) => hunk.hunkSpecs ?? "");
  return fnv1a32(
    [
      fileDiffIdentityKey(fileDiff),
      ...hunkSpecs,
      ...fileDiff.deletionLines,
      "\u0001",
      ...fileDiff.additionLines,
    ].join("\u0000"),
  );
}

export function diffFileEntries(files: readonly FileDiffMetadata[]): DiffFileEntry[] {
  const occurrences = new Map<string, number>();
  return files.map((fileDiff) => {
    const identityKey = fileDiffIdentityKey(fileDiff);
    const occurrence = occurrences.get(identityKey) ?? 0;
    occurrences.set(identityKey, occurrence + 1);
    return {
      fileDiff,
      filePath: fileDiffPath(fileDiff),
      fileKey: occurrence === 0 ? identityKey : `${identityKey}\u0000${occurrence}`,
      fileVersion: fileDiffContentVersion(fileDiff),
    };
  });
}

export function diffLineStat(files: readonly FileDiffMetadata[]): DiffLineStat {
  const stat = { additions: 0, deletions: 0 };
  for (const file of files) {
    for (const hunk of file.hunks) {
      stat.additions += hunk.additionLines;
      stat.deletions += hunk.deletionLines;
    }
  }
  return stat;
}

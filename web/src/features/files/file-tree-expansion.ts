import { parentDirectory, type TreeEntry } from "~/features/files/tree-entry";

export interface FileTreeExpansionModel {
  getItem(path: string): unknown;
}

interface DirectoryHandle {
  isDirectory(): boolean;
  isExpanded(): boolean;
  expand(): void;
  collapse(): void;
}

function isDirectoryHandle(item: unknown): item is DirectoryHandle {
  return (
    typeof item === "object" &&
    item !== null &&
    "isDirectory" in item &&
    typeof item.isDirectory === "function" &&
    item.isDirectory() === true &&
    "isExpanded" in item &&
    typeof item.isExpanded === "function" &&
    "expand" in item &&
    typeof item.expand === "function" &&
    "collapse" in item &&
    typeof item.collapse === "function"
  );
}

function asDirectoryHandle(item: unknown): DirectoryHandle | null {
  return isDirectoryHandle(item) ? item : null;
}

export function areAllDirectoriesExpanded(
  model: FileTreeExpansionModel,
  directoryPaths: readonly string[],
): boolean {
  return (
    directoryPaths.length > 0 &&
    directoryPaths.every((path) => {
      const item = asDirectoryHandle(model.getItem(path));
      return item !== null && item.isExpanded();
    })
  );
}

export function setAllDirectoriesExpanded(
  model: FileTreeExpansionModel,
  directoryPaths: readonly string[],
  expanded: boolean,
): void {
  for (const path of directoryPaths) {
    const item = asDirectoryHandle(model.getItem(path));
    if (item === null || item.isExpanded() === expanded) continue;
    if (expanded) item.expand();
    else item.collapse();
  }
}

export function onlyChildren(entries: readonly TreeEntry[]): ReadonlyMap<string, TreeEntry | null> {
  const result = new Map<string, TreeEntry | null>();
  for (const entry of entries) {
    const parent = parentDirectory(entry.path);
    result.set(parent, result.has(parent) ? null : entry);
  }
  return result;
}

export function coalesceReentrantCalls(run: () => void): () => void {
  let running = false;
  let calledAgain = false;
  return () => {
    if (running) {
      calledAgain = true;
      return;
    }
    running = true;
    try {
      do {
        calledAgain = false;
        run();
      } while (calledAgain);
    } finally {
      running = false;
    }
  };
}

const expandedDirectoriesStorageKey = "miko.fileTreeExpandedDirectories";
const maxStoredRoots = 20;
const maxStoredPathsPerRoot = 100;

interface StoredRoot {
  root: string;
  paths: string[];
}

function isStoredRoot(value: unknown): value is StoredRoot {
  if (typeof value !== "object" || value === null) return false;
  if (!("root" in value) || typeof value.root !== "string") return false;
  if (!("paths" in value) || !Array.isArray(value.paths)) return false;
  return value.paths.every((path) => typeof path === "string");
}

function readStoredRoots(storage: Storage): StoredRoot[] {
  try {
    const parsed: unknown = JSON.parse(storage.getItem(expandedDirectoriesStorageKey) ?? "[]");
    return Array.isArray(parsed) ? parsed.filter(isStoredRoot) : [];
  } catch {
    return [];
  }
}

function pathDepth(path: string): number {
  return path.split("/").length;
}

function nearestToRoot(paths: readonly string[]): string[] {
  if (paths.length <= maxStoredPathsPerRoot) return [...paths];
  return paths
    .toSorted((left, right) => pathDepth(left) - pathDepth(right))
    .slice(0, maxStoredPathsPerRoot);
}

export function readExpandedDirectories(storage: Storage, root: string): string[] {
  return nearestToRoot(readStoredRoots(storage).find((entry) => entry.root === root)?.paths ?? []);
}

export function writeExpandedDirectories(
  storage: Storage,
  root: string,
  paths: readonly string[],
): void {
  const others = readStoredRoots(storage).filter((entry) => entry.root !== root);
  const next = paths.length > 0 ? [{ root, paths: nearestToRoot(paths) }, ...others] : others;
  try {
    storage.setItem(expandedDirectoriesStorageKey, JSON.stringify(next.slice(0, maxStoredRoots)));
  } catch (error) {
    console.error("Could not remember the open folders.", error);
  }
}

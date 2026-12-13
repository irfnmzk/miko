import type { FileEntry } from "~/api/types";
import type { TreeEntry } from "~/features/files/tree-entry";

export type DirectoryListings = ReadonlyMap<string, readonly TreeEntry[]>;

export function treeEntryOf(entry: FileEntry): TreeEntry {
  return { path: entry.path, kind: entry.isDirectory ? "directory" : "file" };
}

function isRemovedDescendant(
  path: string,
  directoryPath: string,
  childDirectories: ReadonlySet<string>,
): boolean {
  const prefix = directoryPath === "" ? "" : `${directoryPath}/`;
  if (path === directoryPath || !path.startsWith(prefix)) return false;
  const slash = path.indexOf("/", prefix.length);
  return !childDirectories.has(slash === -1 ? path : path.slice(0, slash));
}

function sameEntries(left: readonly TreeEntry[] | undefined, right: readonly TreeEntry[]): boolean {
  return (
    left?.length === right.length &&
    right.every(
      (entry, index) => entry.path === left[index]?.path && entry.kind === left[index]?.kind,
    )
  );
}

export function withListing(
  listings: DirectoryListings,
  directoryPath: string,
  children: readonly TreeEntry[],
): { listings: DirectoryListings; removed: string[] } {
  const childDirectories = new Set(
    children.filter((entry) => entry.kind === "directory").map((entry) => entry.path),
  );
  const removed = [...listings.keys()].filter((path) =>
    isRemovedDescendant(path, directoryPath, childDirectories),
  );
  if (removed.length === 0 && sameEntries(listings.get(directoryPath), children)) {
    return { listings, removed };
  }
  const next = new Map(listings).set(directoryPath, children);
  for (const path of removed) next.delete(path);
  return { listings: next, removed };
}

export function flattenListings(listings: DirectoryListings): TreeEntry[] {
  const entries: TreeEntry[] = [];
  const visit = (path: string) => {
    for (const entry of listings.get(path) ?? []) {
      entries.push(entry);
      if (entry.kind === "directory") visit(entry.path);
    }
  };
  visit("");
  return entries;
}

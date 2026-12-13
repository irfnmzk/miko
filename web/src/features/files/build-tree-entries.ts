import { treePath, type TreeEntry } from "~/features/files/tree-entry";

export interface TreeEntries {
  entries: TreeEntry[];
  entryKinds: ReadonlyMap<string, TreeEntry["kind"]>;
  treePaths: string[];
  directoryPaths: string[];
}

function withSearchMatches(
  directoryEntries: readonly TreeEntry[],
  searchMatches: readonly string[],
): Map<string, TreeEntry> {
  const result = new Map(directoryEntries.map((entry) => [entry.path, entry]));
  for (const path of searchMatches) {
    if (!result.has(path)) result.set(path, { path, kind: "file" });
    const segments = path.split("/");
    for (let index = 1; index < segments.length; index++) {
      const ancestor = segments.slice(0, index).join("/");
      if (!result.has(ancestor)) result.set(ancestor, { path: ancestor, kind: "directory" });
    }
  }
  return result;
}

export function buildTreeEntries(
  directoryEntries: readonly TreeEntry[],
  searchMatches: readonly string[],
): TreeEntries {
  const entries = [...withSearchMatches(directoryEntries, searchMatches).values()];
  return {
    entries,
    entryKinds: new Map(entries.map((entry) => [entry.path, entry.kind] as const)),
    treePaths: entries.map(treePath),
    directoryPaths: entries.filter((entry) => entry.kind === "directory").map(treePath),
  };
}

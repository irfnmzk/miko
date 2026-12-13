export interface TreeEntry {
  path: string;
  kind: "file" | "directory";
}

export function treePath(entry: TreeEntry): string {
  return entry.kind === "directory" ? `${entry.path}/` : entry.path;
}

export function parentDirectory(path: string): string {
  return path.slice(0, Math.max(0, path.lastIndexOf("/")));
}

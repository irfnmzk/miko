export const initialFolderQuery = "~/";

export interface FolderBrowseTarget {
  directory: string;
  filter: string;
}

export function folderBrowseTarget(query: string): FolderBrowseTarget {
  const lastSeparator = query.lastIndexOf("/");
  if (lastSeparator === -1) return { directory: "", filter: query };
  return {
    directory: query.slice(0, lastSeparator + 1),
    filter: query.slice(lastSeparator + 1),
  };
}

export function childFolderQuery(directory: string, folderName: string): string {
  return `${directory}${folderName}/`;
}

export function parentFolderQuery(directory: string, absoluteParent: string): string {
  const trimmed = directory.replace(/\/+$/, "");
  const lastSeparator = trimmed.lastIndexOf("/");
  const segment = trimmed.slice(lastSeparator + 1);
  const canCutSegment = lastSeparator >= 0 && segment !== "~" && segment !== "..";
  if (canCutSegment) return trimmed.slice(0, lastSeparator + 1);
  return absoluteParent.endsWith("/") ? absoluteParent : `${absoluteParent}/`;
}

export function projectPathFromQuery(query: string): string {
  const trimmed = query.trim();
  if (trimmed.length > 1 && trimmed.endsWith("/")) return trimmed.replace(/\/+$/, "");
  return trimmed;
}

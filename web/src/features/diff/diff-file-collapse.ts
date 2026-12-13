export function toggledFileKeys(current: ReadonlySet<string>, fileKey: string): Set<string> {
  const next = new Set(current);
  if (next.has(fileKey)) next.delete(fileKey);
  else next.add(fileKey);
  return next;
}

export function withFileCollapsed(
  current: ReadonlySet<string>,
  fileKey: string,
  collapsed: boolean,
): ReadonlySet<string> {
  if (current.has(fileKey) === collapsed) return current;
  const next = new Set(current);
  if (collapsed) next.add(fileKey);
  else next.delete(fileKey);
  return next;
}

export function allFilesCollapsed(
  fileKeys: readonly string[],
  collapsed: ReadonlySet<string>,
): boolean {
  return fileKeys.length > 0 && fileKeys.every((fileKey) => collapsed.has(fileKey));
}

export function toggledAllFiles(
  fileKeys: readonly string[],
  collapsed: ReadonlySet<string>,
): Set<string> {
  return allFilesCollapsed(fileKeys, collapsed) ? new Set() : new Set(fileKeys);
}

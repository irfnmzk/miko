function trimTrailingSlashes(path: string): string {
  return path.replace(/\/+$/, "");
}

function relativeToFolder(path: string, folder: string): string | null {
  const prefix = `${trimTrailingSlashes(folder)}/`;
  if (folder === "" || !path.startsWith(prefix)) return null;
  return path.slice(prefix.length);
}

export function sessionRelativePath(path: string, sessionFolder: string): string | null {
  if (!path.startsWith("/")) return path.replace(/^\.\//, "");
  return relativeToFolder(path, sessionFolder);
}

function endsWithPathSegments(path: string, segments: string): boolean {
  return path === segments || path.endsWith(`/${segments}`);
}

export function matchDiffFilePath(
  toolCallPath: string,
  sessionFolder: string,
  patchPaths: readonly string[],
): string | null {
  const relative = relativeToFolder(toolCallPath, sessionFolder);
  if (relative !== null && patchPaths.includes(relative)) return relative;
  if (patchPaths.includes(toolCallPath)) return toolCallPath;
  const suffixMatches = patchPaths.filter((patchPath) =>
    endsWithPathSegments(toolCallPath, patchPath),
  );
  if (suffixMatches.length === 0) return null;
  return suffixMatches.reduce((longest, candidate) =>
    candidate.length > longest.length ? candidate : longest,
  );
}

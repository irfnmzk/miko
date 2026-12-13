export async function loadFileAncestors(
  selectedPath: string,
  load: (directoryPath: string) => Promise<void>,
  signal: AbortSignal,
) {
  const segments = selectedPath.split("/");
  const ancestors = segments.map((_segment, index) => segments.slice(0, index).join("/"));
  await Promise.all(
    ancestors.map((ancestor) => (signal.aborted ? Promise.resolve() : load(ancestor))),
  );
}

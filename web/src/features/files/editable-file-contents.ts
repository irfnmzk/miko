import type { FileContents } from "@pierre/diffs";

import { fnv1a32 } from "~/features/diff/diff-rendering";

export function editableFileContents(
  sessionId: string,
  path: string,
  revision: string,
  contents: string,
): FileContents {
  const contentHash = `${contents.length}:${fnv1a32(contents).toString(36)}`;
  return {
    name: path,
    contents,
    cacheKey: `editor:${sessionId}:${path}:${revision}:${contentHash}`,
  };
}

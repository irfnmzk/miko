import { useEffect } from "react";

import { matchDiffFilePath } from "~/features/diff/diff-file-path";
import type { DiffFileEntry } from "~/features/diff/diff-rendering";
import { finishDiffReveal, useDiffPanelStore } from "~/state/diff-panel-store";

export function useDiffRevealRequest(
  sessionId: string,
  sessionFolder: string,
  entries: readonly DiffFileEntry[],
  reveal: (fileKey: string) => void,
) {
  const request = useDiffPanelStore((state) => state.revealBySession[sessionId]);

  useEffect(() => {
    if (request === undefined || !request.pending) return;
    const patchPaths = entries.map((entry) => entry.filePath);
    const path = matchDiffFilePath(request.path, sessionFolder, patchPaths);
    const entry = entries.find((candidate) => candidate.filePath === path);
    if (entry === undefined) return;
    finishDiffReveal(sessionId);
    reveal(entry.fileKey);
  }, [request, entries, sessionFolder, sessionId, reveal]);

  return request?.requestId ?? 0;
}

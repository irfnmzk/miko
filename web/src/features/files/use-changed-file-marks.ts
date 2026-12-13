import type { GitStatusEntry } from "@pierre/trees";
import { useMemo } from "react";

import { DiffUncommitted } from "~/api/types";
import { renderablePatch } from "~/features/diff/diff-rendering";
import { useSessionDiff } from "~/features/diff/use-session-diff";
import { changedFileMarks } from "~/features/files/changed-file-marks";

const noMarks: GitStatusEntry[] = [];

export function useChangedFileMarks(sessionId: string, refreshKey: string): GitStatusEntry[] {
  const { diff } = useSessionDiff(sessionId, DiffUncommitted, refreshKey);
  const patch = diff?.patch ?? "";
  return useMemo(() => {
    const renderable = renderablePatch(patch, "file-marks");
    return renderable?.kind === "files" ? changedFileMarks(renderable.files) : noMarks;
  }, [patch]);
}

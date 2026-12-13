import type { CodeViewDiffItem } from "@pierre/diffs";
import { useCallback, useMemo } from "react";

import type { Item, Session } from "~/api/types";
import { completedFileChangesKey } from "~/features/diff/diff-refresh-key";
import {
  diffFileEntries,
  diffLineStat,
  fnv1a32,
  renderablePatch,
  type DiffFileEntry,
} from "~/features/diff/diff-rendering";
import { defaultDiffScope } from "~/features/diff/diff-scope";
import { allFilesCollapsed } from "~/features/diff/diff-file-collapse";
import { useCodeViewFileReveal } from "~/features/diff/use-code-view-file-reveal";
import { useCollapsedFiles } from "~/features/diff/use-collapsed-files";
import { useDiffRevealRequest } from "~/features/diff/use-diff-reveal-request";
import { useSessionDiff } from "~/features/diff/use-session-diff";
import { useTurnEndCount } from "~/features/diff/use-turn-end-count";
import { useAppearance } from "~/lib/use-appearance";
import { useDiffPanelStore } from "~/state/diff-panel-store";

const noEntries: DiffFileEntry[] = [];

function codeViewItems(
  entries: readonly DiffFileEntry[],
  collapsed: ReadonlySet<string>,
): CodeViewDiffItem[] {
  return entries.map((entry) => {
    const isCollapsed = collapsed.has(entry.fileKey);
    return {
      id: entry.fileKey,
      type: "diff",
      fileDiff: entry.fileDiff,
      collapsed: isCollapsed,
      version: fnv1a32(`${entry.fileVersion}:${isCollapsed ? "1" : "0"}`),
    };
  });
}

export function useDiffPanel(session: Session, items: readonly Item[]) {
  const storedScope = useDiffPanelStore((state) => state.scopeBySession[session.id]);
  const scope = storedScope ?? defaultDiffScope(session);
  const turnEnds = useTurnEndCount(session.running);
  const revealRequestId = useDiffPanelStore(
    (state) => state.revealBySession[session.id]?.requestId ?? 0,
  );
  const refreshKey = `${turnEnds}:${revealRequestId}:${completedFileChangesKey(items)}`;
  const sessionDiff = useSessionDiff(session.id, scope, refreshKey);
  const appearance = useAppearance();
  const patch = sessionDiff.diff?.patch ?? "";
  const renderable = useMemo(
    () => renderablePatch(patch, `diff-panel:${appearance}`),
    [patch, appearance],
  );
  const entries = useMemo(
    () => (renderable?.kind === "files" ? diffFileEntries(renderable.files) : noEntries),
    [renderable],
  );
  const lineStat = useMemo(() => diffLineStat(entries.map((entry) => entry.fileDiff)), [entries]);
  const collapse = useCollapsedFiles(`${session.id}:${scope}`);
  const fileReveal = useCodeViewFileReveal();
  const { expand } = collapse;
  const revealFile = useCallback(
    (fileKey: string) => {
      expand(fileKey);
      fileReveal.request(fileKey);
    },
    [expand, fileReveal],
  );
  useDiffRevealRequest(session.id, session.cwd, entries, revealFile);
  const fileKeys = entries.map((entry) => entry.fileKey);

  return {
    scope,
    sessionDiff,
    renderable,
    entries,
    lineStat,
    collapse,
    fileReveal,
    fileKeys,
    allCollapsed: allFilesCollapsed(fileKeys, collapse.collapsed),
    codeViewItems: codeViewItems(entries, collapse.collapsed),
  };
}

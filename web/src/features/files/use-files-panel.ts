import { useCallback, useEffect, useRef, useState } from "react";

import type { Item, Session } from "~/api/types";
import { completedFileChangesKey } from "~/features/diff/diff-refresh-key";
import { useTurnEndCount } from "~/features/diff/use-turn-end-count";
import { readExplorerOpen, writeExplorerOpen } from "~/features/files/explorer-open-preference";
import {
  fileSaveSessions,
  overwriteFileOnDisk,
  reloadFileFromDisk,
} from "~/features/files/file-save-session-instance";
import { useChangedFileMarks } from "~/features/files/use-changed-file-marks";
import { useFileContent } from "~/features/files/use-file-content";
import { useFileIndex } from "~/features/files/use-file-index";
import { useLiveFileReload } from "~/features/files/use-live-file-reload";
import { useDiffPanelStore } from "~/state/diff-panel-store";
import { openFileInPanel, useRightPanelStore } from "~/state/right-panel-store";

export function useFilesPanel(session: Session, items: readonly Item[]) {
  const sessionId = session.id;
  const request = useRightPanelStore((state) => state.fileBySession[sessionId]);
  const path = request?.path ?? null;
  const [explorerOpen, setExplorerOpen] = useState(() => readExplorerOpen(window.localStorage));
  const defaultWordWrap = useDiffPanelStore((state) => state.wordWrap);
  const [wordWrapOverride, setWordWrapOverride] = useState<boolean | null>(null);
  const [manualRefreshes, setManualRefreshes] = useState(0);
  const turnEnds = useTurnEndCount(session.running);
  const refreshKey = turnEnds + manualRefreshes;
  const content = useFileContent(sessionId, path);
  const fileIndex = useFileIndex(sessionId, String(refreshKey));
  const marksKey = `${refreshKey}:${completedFileChangesKey(items)}:${content.file?.revision ?? ""}`;
  const changedFiles = useChangedFileMarks(sessionId, marksKey);
  useLiveFileReload(items, session.cwd, path, content.reloadIfUnchanged);

  const { reloadIfUnchanged } = content;
  const handledTurnEnds = useRef(turnEnds);
  useEffect(() => {
    if (handledTurnEnds.current === turnEnds) return;
    handledTurnEnds.current = turnEnds;
    reloadIfUnchanged();
  }, [turnEnds, reloadIfUnchanged]);

  const openFile = useCallback(
    (filePath: string) => openFileInPanel(sessionId, filePath),
    [sessionId],
  );
  const toggleExplorer = () => {
    const next = !explorerOpen;
    setExplorerOpen(next);
    writeExplorerOpen(window.localStorage, next);
  };
  const target = path === null ? null : { sessionId, path };

  return {
    path,
    revealId: request?.revealId ?? 0,
    file: content.file,
    readError: content.error,
    retryRead: content.reload,
    showExplorer: path === null || explorerOpen,
    explorerOpen,
    toggleExplorer,
    wordWrap: wordWrapOverride ?? defaultWordWrap,
    toggleWordWrap: () => setWordWrapOverride(!(wordWrapOverride ?? defaultWordWrap)),
    refreshKey,
    refresh: () => {
      setManualRefreshes((count) => count + 1);
      reloadIfUnchanged();
    },
    indexedPaths: fileIndex.paths,
    changedFiles,
    openFile,
    reloadFromDisk: () => {
      if (target) reloadFileFromDisk(target);
    },
    overwriteOnDisk: () => {
      if (target) overwriteFileOnDisk(target);
    },
    retrySave: () => {
      if (target) fileSaveSessions.flush(target);
    },
  };
}

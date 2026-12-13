import { hasUnsavedChanges, openFileKey } from "~/features/files/open-file-state";
import { useOpenFilesStore } from "~/state/open-files-store";
import { useRightPanelStore } from "~/state/right-panel-store";

export function useOpenFilePending(sessionId: string): boolean {
  const path = useRightPanelStore((state) => state.fileBySession[sessionId]?.path);
  return useOpenFilesStore((state) =>
    path === undefined ? false : hasUnsavedChanges(state.filesByKey[openFileKey(sessionId, path)]),
  );
}

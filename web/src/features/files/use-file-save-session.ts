import { useEffect } from "react";

import { fileSaveSessions } from "~/features/files/file-save-session-instance";
import { setOpenFilePending } from "~/state/open-files-store";

export function useFileSaveSession(sessionId: string, path: string) {
  useEffect(
    () =>
      fileSaveSessions.acquire({ sessionId, path }, (pendingPath, pending) =>
        setOpenFilePending(sessionId, pendingPath, pending),
      ),
    [sessionId, path],
  );
}

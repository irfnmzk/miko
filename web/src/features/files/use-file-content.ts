import { useCallback, useEffect, useState } from "react";

import { ApiError, describeError, readFile } from "~/api/client";
import type { FileContent } from "~/api/types";
import { hasUnsavedChanges, openFileKey } from "~/features/files/open-file-state";
import { readOpenFile, receiveOpenFile, useOpenFilesStore } from "~/state/open-files-store";

interface FileReadError {
  key: string;
  message: string;
}

function readErrorMessage(error: unknown): string {
  if (error instanceof ApiError && error.status === 404) return "This file no longer exists.";
  return describeError(error, "Could not read the file.");
}

export function useFileContent(sessionId: string, path: string | null) {
  const key = path === null ? null : openFileKey(sessionId, path);
  const file = useOpenFilesStore((state) => (key === null ? undefined : state.filesByKey[key]));
  const [readError, setReadError] = useState<FileReadError | null>(null);

  const applyFile = useCallback(
    (content: FileContent) => {
      receiveOpenFile(sessionId, content);
      setReadError(null);
    },
    [sessionId],
  );

  const applyError = useCallback(
    (error: unknown) => {
      if (key !== null) setReadError({ key, message: readErrorMessage(error) });
    },
    [key],
  );

  useEffect(() => {
    if (path === null) return undefined;
    let current = true;
    readFile(sessionId, path)
      .then((content) => {
        if (current) applyFile(content);
      })
      .catch((error: unknown) => {
        if (current) applyError(error);
      });
    return () => {
      current = false;
    };
  }, [sessionId, path, applyFile, applyError]);

  const reload = useCallback(() => {
    if (path === null) return;
    readFile(sessionId, path).then(applyFile, applyError);
  }, [sessionId, path, applyFile, applyError]);

  const reloadIfUnchanged = useCallback(() => {
    if (path === null || hasUnsavedChanges(readOpenFile(sessionId, path))) return;
    reload();
  }, [reload, sessionId, path]);

  return {
    file,
    error: readError?.key === key ? readError.message : null,
    reload,
    reloadIfUnchanged,
  };
}

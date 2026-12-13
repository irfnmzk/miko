import { create } from "zustand";

import type { FileContent } from "~/api/types";
import {
  conflictedFile,
  editedFile,
  failedFile,
  openFileKey,
  overwritingFile,
  receivedFile,
  reloadedFile,
  savedFile,
  type OpenFile,
} from "~/features/files/open-file-state";

interface OpenFilesState {
  filesByKey: Record<string, OpenFile>;
}

export const useOpenFilesStore = create<OpenFilesState>(() => ({ filesByKey: {} }));

export function readOpenFile(sessionId: string, path: string): OpenFile | undefined {
  return useOpenFilesStore.getState().filesByKey[openFileKey(sessionId, path)];
}

function updateOpenFile(
  sessionId: string,
  path: string,
  update: (file: OpenFile) => OpenFile,
): void {
  const key = openFileKey(sessionId, path);
  useOpenFilesStore.setState((state) => {
    const file = state.filesByKey[key];
    if (file === undefined) return {};
    return { filesByKey: { ...state.filesByKey, [key]: update(file) } };
  });
}

export function receiveOpenFile(sessionId: string, file: FileContent): void {
  const key = openFileKey(sessionId, file.path);
  useOpenFilesStore.setState((state) => ({
    filesByKey: { ...state.filesByKey, [key]: receivedFile(state.filesByKey[key], file) },
  }));
}

export function editOpenFile(sessionId: string, path: string, contents: string): void {
  updateOpenFile(sessionId, path, (file) => editedFile(file, contents));
}

export function markOpenFileSaved(
  sessionId: string,
  path: string,
  sent: string,
  saved: FileContent,
): void {
  updateOpenFile(sessionId, path, (file) => savedFile(file, sent, saved));
}

export function markOpenFileConflict(sessionId: string, path: string, current: FileContent): void {
  updateOpenFile(sessionId, path, (file) => conflictedFile(file, current));
}

export function markOpenFileFailed(sessionId: string, path: string, message: string): void {
  updateOpenFile(sessionId, path, (file) => failedFile(file, message));
}

export function setOpenFilePending(sessionId: string, path: string, pending: boolean): void {
  updateOpenFile(sessionId, path, (file) =>
    file.pending === pending ? file : { ...file, pending },
  );
}

export function reloadOpenFileConflict(sessionId: string, path: string): void {
  updateOpenFile(sessionId, path, reloadedFile);
}

export function overwriteOpenFileConflict(sessionId: string, path: string): void {
  updateOpenFile(sessionId, path, overwritingFile);
}

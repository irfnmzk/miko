import { describeError, saveFile } from "~/api/client";
import { createFileSaveSessions, type FileSaveTarget } from "~/features/files/file-save-sessions";
import {
  markOpenFileConflict,
  markOpenFileFailed,
  markOpenFileSaved,
  overwriteOpenFileConflict,
  readOpenFile,
  reloadOpenFileConflict,
} from "~/state/open-files-store";

async function persistFile({ sessionId, path }: FileSaveTarget, contents: string) {
  const file = readOpenFile(sessionId, path);
  if (file === undefined) return false;
  try {
    const result = await saveFile(sessionId, path, {
      content: contents,
      baseRevision: file.revision,
    });
    if (result.kind === "conflict") {
      markOpenFileConflict(sessionId, path, result.current);
      return false;
    }
    markOpenFileSaved(sessionId, path, contents, result.file);
    return true;
  } catch (error) {
    markOpenFileFailed(sessionId, path, describeError(error, "Could not save the file."));
    return false;
  }
}

export const fileSaveSessions = createFileSaveSessions({
  debounceMs: 500,
  persist: persistFile,
  confirm: ({ sessionId, path }) => readOpenFile(sessionId, path)?.draft === null,
  readUnsaved: ({ sessionId, path }) => readOpenFile(sessionId, path)?.draft ?? null,
});

export function overwriteFileOnDisk(target: FileSaveTarget) {
  overwriteOpenFileConflict(target.sessionId, target.path);
  fileSaveSessions.flush(target);
}

export function reloadFileFromDisk(target: FileSaveTarget) {
  fileSaveSessions.discard(target);
  reloadOpenFileConflict(target.sessionId, target.path);
}

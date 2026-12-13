import type { FileContent } from "~/api/types";

export interface OpenFile {
  path: string;
  content: string;
  revision: string;
  size: number;
  editable: boolean;
  draft: string | null;
  conflict: FileContent | null;
  saveError: string | null;
  pending: boolean;
}

export function openFileKey(sessionId: string, path: string): string {
  return `${sessionId}\u0000${path}`;
}

export function hasUnsavedChanges(file: OpenFile | undefined): boolean {
  return file !== undefined && (file.draft !== null || file.pending);
}

export function receivedFile(previous: OpenFile | undefined, file: FileContent): OpenFile {
  if (previous !== undefined && previous.draft !== null) return previous;
  return {
    path: file.path,
    content: file.content,
    revision: file.revision,
    size: file.size,
    editable: file.editable,
    draft: null,
    conflict: null,
    saveError: null,
    pending: previous?.pending ?? false,
  };
}

export function editedFile(file: OpenFile, contents: string): OpenFile {
  return { ...file, draft: contents };
}

export function savedFile(file: OpenFile, sent: string, saved: FileContent): OpenFile {
  return {
    ...file,
    content: saved.content,
    revision: saved.revision,
    size: saved.size,
    editable: saved.editable,
    draft: file.draft === sent ? null : file.draft,
    conflict: null,
    saveError: null,
  };
}

export function conflictedFile(file: OpenFile, current: FileContent): OpenFile {
  return { ...file, conflict: current, saveError: null };
}

export function failedFile(file: OpenFile, message: string): OpenFile {
  return { ...file, saveError: message };
}

export function reloadedFile(file: OpenFile): OpenFile {
  const current = file.conflict;
  if (current === null) return file;
  return {
    ...receivedFile(undefined, current),
    pending: file.pending,
  };
}

export function overwritingFile(file: OpenFile): OpenFile {
  const current = file.conflict;
  if (current === null) return file;
  return { ...file, revision: current.revision, conflict: null, saveError: null };
}

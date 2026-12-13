import {
  normalizeLineBreaks,
  type File as FileInstance,
  type PostRenderPhase,
} from "@pierre/diffs";
import { Editor, type EditorChangeEvent, type EditorFactory } from "@pierre/diffs/edit";
import { useEffect, useRef, useState } from "react";

import { editableFileContents } from "~/features/files/editable-file-contents";
import { installFileEditorDismissal } from "~/features/files/file-editor-dismissal";
import { fileSaveSessions } from "~/features/files/file-save-session-instance";
import { useEditableAfterHighlight } from "~/features/files/use-editable-after-highlight";
import { useFileSaveSession } from "~/features/files/use-file-save-session";
import { editOpenFile, readOpenFile } from "~/state/open-files-store";

export const createFileEditor: EditorFactory<undefined, undefined> = (
  editorType,
  options,
  editStateKey,
) => new Editor(editorType, options, editStateKey);

type FileEditor = Editor<"file">;

function knownContents(sessionId: string, path: string): string | undefined {
  const file = readOpenFile(sessionId, path);
  return file?.draft ?? file?.content;
}

export function useEditableFileSurface({
  sessionId,
  path,
  revision,
  contents,
}: {
  sessionId: string;
  path: string;
  revision: string;
  contents: string;
}) {
  useFileSaveSession(sessionId, path);
  const [externalFile, setExternalFile] = useState(() =>
    editableFileContents(sessionId, path, revision, contents),
  );
  const [editedContents, setEditedContents] = useState<string | null>(null);
  if (contents !== (editedContents ?? externalFile.contents)) {
    setExternalFile(editableFileContents(sessionId, path, revision, contents));
    setEditedContents(null);
  }
  const { ready, onPostRender } = useEditableAfterHighlight(externalFile);
  const editorRef = useRef<FileEditor | null>(null);
  const surfaceRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const root = surfaceRef.current;
    if (!root) return undefined;
    return installFileEditorDismissal({
      root,
      clearSelections: () => editorRef.current?.setSelections([]),
    });
  }, []);

  const handleEditChange = ({ file, editor }: EditorChangeEvent<"file", undefined, undefined>) => {
    if (
      editedContents === null &&
      normalizeLineBreaks(file.contents) === normalizeLineBreaks(externalFile.contents)
    ) {
      editor.getEditState()?.document?.clearHistory();
      return;
    }
    if (file.contents === knownContents(sessionId, path)) return;
    setEditedContents(file.contents);
    editOpenFile(sessionId, path, file.contents);
    fileSaveSessions.change({ sessionId, path }, file.contents);
  };

  const handlePostRender = (_node: HTMLElement, instance: FileInstance, phase: PostRenderPhase) => {
    onPostRender(instance.file, phase);
  };

  return {
    surfaceRef,
    externalFile,
    editable: ready,
    editorOptions: {
      onAttach: (editor: FileEditor) => {
        editorRef.current = editor;
      },
      onComplete: () => {
        editorRef.current = null;
      },
    },
    handleEditChange,
    handlePostRender,
  };
}

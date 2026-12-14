import type { Editor, JSONContent, TiptapEditorHTMLElement } from "@tiptap/core";
import { newlineInCode, splitBlockKeepMarks } from "@tiptap/pm/commands";
import type { EditorView } from "@tiptap/pm/view";
import { useEditor } from "@tiptap/react";
import { useLayoutEffect, useRef } from "react";

import {
  convertCodeFenceOnEnter,
  exitCodeBlockOnTrailingBlankLines,
  indentCodeBlock,
  indentedNewlineInCodeBlock,
  selectionInOneCodeBlock,
} from "~/features/composer/composer-code-block-commands";
import { composerExtensions } from "~/features/composer/composer-extensions";
import { serializeComposerDoc } from "~/features/composer/composer-markdown";

export interface ComposerEditorChange {
  text: string;
  isEmpty: boolean;
  content: JSONContent;
}

export interface ComposerEditorCallbacks {
  onChange: (editor: Editor, change: ComposerEditorChange) => void;
  onSelectionChange: (editor: Editor) => void;
  onCommandKey: (editor: Editor, key: string, event: KeyboardEvent) => boolean;
  onFiles: (files: File[]) => void;
}

const editorClassName =
  "composer-tiptap -m-1 block max-h-52 min-h-[round(up,calc(2lh+--spacing(2)),1px)] overflow-y-auto p-1 whitespace-pre-wrap wrap-break-word bg-transparent leading-relaxed text-foreground focus:outline-none";

function isComposingEnter(event: KeyboardEvent): boolean {
  return event.key === "Enter" && (event.isComposing || event.keyCode === 229);
}

function handleCodeBlockKey(view: EditorView, event: KeyboardEvent): boolean {
  if (!selectionInOneCodeBlock(view.state) || event.metaKey || event.ctrlKey) return false;
  const dispatch = view.dispatch.bind(view);
  if (event.key === "Tab") {
    return indentCodeBlock(view.state, event.shiftKey ? "out" : "in", dispatch);
  }
  if (event.key !== "Enter") return false;
  return (
    exitCodeBlockOnTrailingBlankLines(view) ||
    indentedNewlineInCodeBlock(view.state, dispatch) ||
    newlineInCode(view.state, (transaction) => view.dispatch(transaction.scrollIntoView()))
  );
}

function splitLine(editor: Editor): boolean {
  const listItem = editor.isActive("taskItem") ? "taskItem" : "listItem";
  if (editor.isActive("taskItem") || editor.isActive("listItem")) {
    if (editor.commands.splitListItem(listItem)) return true;
    if (editor.commands.liftListItem(listItem)) return true;
  }
  return editor
    .chain()
    .command(({ state, dispatch }) => splitBlockKeepMarks(state, dispatch))
    .scrollIntoView()
    .run();
}

function editorOf(view: EditorView): Editor | null {
  return (view.dom as TiptapEditorHTMLElement).editor ?? null;
}

function transferredFiles(data: DataTransfer | null): File[] {
  return Array.from(data?.files ?? []);
}

export function useComposerEditor(input: {
  initialContent: JSONContent | null;
  placeholder: string;
  callbacks: ComposerEditorCallbacks;
}) {
  const callbacksRef = useRef(input.callbacks);
  useLayoutEffect(() => {
    callbacksRef.current = input.callbacks;
  });

  const emitChange = (editor: Editor) => {
    const content = editor.getJSON();
    callbacksRef.current.onChange(editor, {
      text: serializeComposerDoc(content),
      isEmpty: editor.isEmpty,
      content,
    });
  };

  const editor = useEditor({
    extensions: composerExtensions,
    content: input.initialContent ?? "",
    autofocus: "end",
    enablePasteRules: false,
    immediatelyRender: true,
    shouldRerenderOnTransaction: false,
    onUpdate: ({ editor: updated }) => emitChange(updated),
    onSelectionUpdate: ({ editor: updated }) => callbacksRef.current.onSelectionChange(updated),
    editorProps: {
      attributes: {
        class: editorClassName,
        "data-testid": "composer-editor",
        "data-composer-rich-text": "true",
        role: "textbox",
        "aria-multiline": "true",
        "aria-label": "Message",
        "aria-placeholder": input.placeholder,
      },
      handleKeyDown: (view, event) => {
        if (isComposingEnter(event)) {
          event.stopPropagation();
          return true;
        }
        if (handleCodeBlockKey(view, event)) {
          event.preventDefault();
          return true;
        }
        if (
          event.key === "Enter" &&
          !event.metaKey &&
          !event.ctrlKey &&
          convertCodeFenceOnEnter(view.state, view.dispatch.bind(view))
        ) {
          event.preventDefault();
          return true;
        }
        const viewEditor = editorOf(view);
        if (viewEditor === null) return false;
        if (callbacksRef.current.onCommandKey(viewEditor, event.key, event)) {
          event.preventDefault();
          event.stopPropagation();
          return true;
        }
        if (event.key !== "Enter") return false;
        event.preventDefault();
        return splitLine(viewEditor);
      },
      handlePaste: (_view, event) => {
        const files = transferredFiles(event.clipboardData);
        if (files.length === 0) return false;
        event.preventDefault();
        callbacksRef.current.onFiles(files);
        return true;
      },
      handleDrop: (_view, event, _slice, moved) => {
        const files = transferredFiles(event.dataTransfer);
        if (moved || files.length === 0) return false;
        event.preventDefault();
        callbacksRef.current.onFiles(files);
        return true;
      },
    },
  });
  return editor;
}

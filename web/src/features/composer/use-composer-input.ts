import type { Editor, JSONContent } from "@tiptap/core";
import { useState } from "react";

import type { SlashCommand } from "~/api/types";
import type { ComposerCommandItem } from "~/features/composer/composer-command-items";
import { insertMention } from "~/features/composer/composer-editor-state";
import { type ComposerImage, takeComposerImages } from "~/features/composer/composer-images";
import { serializeComposerDoc } from "~/features/composer/composer-markdown";
import type { PromptHistoryEntry } from "~/features/composer/composer-prompt-history";
import {
  type ComposerEditorChange,
  useComposerEditor,
} from "~/features/composer/use-composer-editor";
import { useComposerMenu } from "~/features/composer/use-composer-menu";
import { usePromptHistory } from "~/features/composer/use-prompt-history";

export interface ComposerMessage {
  text: string;
  images: ComposerImage[];
}

export interface ComposerInputOptions {
  sessionId: string | null;
  initialContent: JSONContent | null;
  slashCommands: readonly SlashCommand[];
  historyEntries: readonly PromptHistoryEntry[];
  blocked: boolean;
  onSubmit: (message: ComposerMessage) => Promise<boolean>;
  onRunCommand: (name: string) => Promise<boolean>;
  onError: (message: string | null) => void;
  onContentChange?: (change: ComposerEditorChange) => void;
}

export const composerPlaceholder = "Ask anything";

function isSubmitKey(key: string, event: KeyboardEvent): boolean {
  return key === "Enter" && !event.shiftKey && !event.altKey && !event.repeat;
}

function isMenuKey(key: string, event: KeyboardEvent): boolean {
  if (event.shiftKey || event.altKey || event.metaKey || event.ctrlKey) return false;
  return ["ArrowDown", "ArrowUp", "Enter", "Tab"].includes(key);
}

let nextImageId = 0;

function composerImage(file: File): ComposerImage {
  nextImageId += 1;
  return {
    id: `image-${Date.now()}-${nextImageId}`,
    file,
    name: file.name || "image",
    mimeType: file.type,
    size: file.size,
  };
}

export function useComposerInput(options: ComposerInputOptions) {
  const [text, setText] = useState(() =>
    options.initialContent ? serializeComposerDoc(options.initialContent) : "",
  );
  const [isEmpty, setIsEmpty] = useState(() => text.length === 0);
  const [images, setImages] = useState<ComposerImage[]>([]);
  const [sending, setSending] = useState(false);
  const menu = useComposerMenu({
    sessionId: options.sessionId,
    slashCommands: options.slashCommands,
  });
  const history = usePromptHistory(options.historyEntries);
  const canSend = !options.blocked && !sending && (text.trim().length > 0 || images.length > 0);

  function addFiles(files: File[]) {
    const intake = takeComposerImages(files, images.length);
    options.onError(intake.error);
    if (intake.accepted.length === 0) return;
    setImages((current) => [...current, ...intake.accepted.map(composerImage)]);
  }

  function clear(editor: Editor) {
    editor.commands.clearContent(true);
    setImages([]);
    history.reset();
  }

  async function submit(editor: Editor) {
    if (!canSend) return;
    const message = { text: text.trim(), images };
    const content = editor.getJSON();
    setSending(true);
    clear(editor);
    try {
      if (await options.onSubmit(message)) return;
      if (editor.isEmpty) editor.commands.setContent(content, { emitUpdate: true });
      setImages((current) => (current.length === 0 ? message.images : current));
    } finally {
      setSending(false);
    }
  }

  async function selectItem(editor: Editor, item: ComposerCommandItem) {
    const trigger = menu.trigger;
    if (trigger === null) return;
    if (item.type === "path") {
      insertMention(editor, trigger, item.path);
      return;
    }
    editor.chain().focus().deleteRange({ from: trigger.from, to: trigger.to }).run();
    if (await options.onRunCommand(item.name)) clear(editor);
  }

  function handleMenuKey(editor: Editor, key: string, event: KeyboardEvent): boolean {
    if (key === "Escape") {
      menu.dismiss();
      return true;
    }
    if (!isMenuKey(key, event)) return false;
    if (key === "ArrowDown" || key === "ArrowUp") {
      if (menu.items.length === 0) return false;
      menu.nudge(key);
      return true;
    }
    if (menu.activeItem === null) return false;
    void selectItem(editor, menu.activeItem);
    return true;
  }

  function handleCommandKey(editor: Editor, key: string, event: KeyboardEvent): boolean {
    if (event.isComposing) return false;
    if (menu.open && handleMenuKey(editor, key, event)) return true;
    if ((key === "ArrowUp" || key === "ArrowDown") && !event.shiftKey) {
      return history.navigate(editor, key === "ArrowUp" ? "backward" : "forward", event);
    }
    if (!isSubmitKey(key, event)) return false;
    void submit(editor);
    return true;
  }

  const editor = useComposerEditor({
    initialContent: options.initialContent,
    placeholder: composerPlaceholder,
    callbacks: {
      onChange: (changed, change) => {
        setText(change.text);
        setIsEmpty(change.isEmpty);
        menu.refresh(changed);
        options.onContentChange?.(change);
      },
      onSelectionChange: (changed) => menu.refresh(changed),
      onCommandKey: handleCommandKey,
      onFiles: addFiles,
    },
  });

  return {
    editor,
    isEmpty,
    images,
    sending,
    canSend,
    menu,
    addFiles,
    removeImage: (imageId: string) =>
      setImages((current) => current.filter((image) => image.id !== imageId)),
    selectMenuItem: (item: ComposerCommandItem) => void selectItem(editor, item),
    submit: () => void submit(editor),
  };
}

export type ComposerInput = ReturnType<typeof useComposerInput>;

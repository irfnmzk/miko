import type { Editor, JSONContent } from "@tiptap/core";
import { useState } from "react";

import type { SlashCommand } from "~/api/types";
import type {
  ComposerCommandItem,
  MentionTarget,
} from "~/features/composer/composer-command-items";
import { insertBotMention, insertMention } from "~/features/composer/composer-editor-state";
import {
  type ComposerAttachment,
  readyAttachmentIds,
} from "~/features/composer/composer-attachments";
import { serializeComposerDoc } from "~/features/composer/composer-markdown";
import type { PromptHistoryEntry } from "~/features/composer/composer-prompt-history";
import {
  type ComposerEditorChange,
  useComposerEditor,
} from "~/features/composer/use-composer-editor";
import { useComposerAttachments } from "~/features/composer/use-composer-attachments";
import { useComposerMenu } from "~/features/composer/use-composer-menu";
import { usePromptHistory } from "~/features/composer/use-prompt-history";

export interface ComposerMessage {
  text: string;
  attachmentIds: string[];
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
  placeholder?: string;
  mentionTargets?: readonly MentionTarget[];
}

export const composerPlaceholder = "Ask anything";

function isSubmitKey(key: string, event: KeyboardEvent): boolean {
  return key === "Enter" && !event.shiftKey && !event.altKey && !event.repeat;
}

function isMenuKey(key: string, event: KeyboardEvent): boolean {
  if (event.shiftKey || event.altKey || event.metaKey || event.ctrlKey) return false;
  return ["ArrowDown", "ArrowUp", "Enter", "Tab"].includes(key);
}

export function useComposerInput(options: ComposerInputOptions) {
  const [text, setText] = useState(() =>
    options.initialContent ? serializeComposerDoc(options.initialContent) : "",
  );
  const [isEmpty, setIsEmpty] = useState(() => text.length === 0);
  const files = useComposerAttachments(options.onError);
  const [sending, setSending] = useState(false);
  const menu = useComposerMenu({
    sessionId: options.sessionId,
    slashCommands: options.slashCommands,
    mentionTargets: options.mentionTargets,
  });
  const history = usePromptHistory(options.historyEntries);
  const attachmentIds = readyAttachmentIds(files.attachments);
  const hasContent = text.trim().length > 0 || files.attachments.length > 0;
  const canSend = !options.blocked && !sending && attachmentIds !== null && hasContent;

  function clear(editor: Editor) {
    editor.commands.clearContent(true);
    files.setAttachments([]);
    history.reset();
  }

  async function submit(editor: Editor) {
    if (!canSend || attachmentIds === null) return;
    const sent: ComposerAttachment[] = files.attachments;
    const message = { text: text.trim(), attachmentIds };
    const content = editor.getJSON();
    setSending(true);
    clear(editor);
    try {
      if (await options.onSubmit(message)) return;
      if (editor.isEmpty) editor.commands.setContent(content, { emitUpdate: true });
      files.setAttachments((current) => (current.length === 0 ? sent : current));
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
    if (item.type === "bot") {
      insertBotMention(editor, trigger, item.botId, item.name);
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
    placeholder: options.placeholder ?? composerPlaceholder,
    callbacks: {
      onChange: (changed, change) => {
        setText(change.text);
        setIsEmpty(change.isEmpty);
        menu.refresh(changed);
        options.onContentChange?.(change);
      },
      onSelectionChange: (changed) => menu.refresh(changed),
      onCommandKey: handleCommandKey,
      onFiles: files.add,
    },
  });

  return {
    editor,
    isEmpty,
    attachments: files.attachments,
    sending,
    canSend,
    menu,
    addFiles: files.add,
    removeAttachment: files.remove,
    retryAttachment: files.retry,
    selectMenuItem: (item: ComposerCommandItem) => void selectItem(editor, item),
    submit: () => void submit(editor),
  };
}

export type ComposerInput = ReturnType<typeof useComposerInput>;

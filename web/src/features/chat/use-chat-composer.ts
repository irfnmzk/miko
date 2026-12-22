import type { JSONContent } from "@tiptap/core";

import { ApiError, describeError, runSessionCommand, sendMessage } from "~/api/client";
import type { Item, Session } from "~/api/types";
import { ItemMessage } from "~/api/types";
import { composerBlocked } from "~/features/chat/composer-blocked";
import { findHarness } from "~/features/composer/harness-selection";
import { buildPromptHistoryEntries } from "~/features/composer/composer-prompt-history";
import { type ComposerMessage, useComposerInput } from "~/features/composer/use-composer-input";
import type { ComposerEditorChange } from "~/features/composer/use-composer-editor";
import { useSessionModelPicker } from "~/features/composer/use-session-model-picker";
import { clearSessionError, setSessionError, upsertItem } from "~/state/sessions-store";

function describeSendFailure(error: unknown): string {
  if (error instanceof ApiError && error.status === 409) return "A turn is already running.";
  return describeError(error, "Could not send the message.");
}

function hasUserMessage(items: readonly Item[]): boolean {
  return items.some((item) => item.kind === ItemMessage && item.role === "user");
}

export function useChatComposer(
  session: Session | null,
  sessionId: string,
  items: Item[],
  frozen = false,
  canUseSessionOptions = true,
  initialContent: JSONContent | null = null,
  onContentChange?: (change: ComposerEditorChange) => void,
) {
  const started = hasUserMessage(items);
  const picker = useSessionModelPicker(session);
  const catalog = picker.selection ? findHarness(picker.catalogs, picker.selection.harness) : null;

  function reportError(message: string | null) {
    if (message === null) clearSessionError(sessionId);
    else setSessionError(sessionId, message);
  }

  async function submit(message: ComposerMessage): Promise<boolean> {
    clearSessionError(sessionId);
    try {
      upsertItem(await sendMessage(sessionId, message.text, message.attachmentIds));
      return true;
    } catch (error) {
      setSessionError(sessionId, describeSendFailure(error));
      return false;
    }
  }

  async function runCommand(name: string): Promise<boolean> {
    clearSessionError(sessionId);
    try {
      await runSessionCommand(sessionId, name);
      return true;
    } catch (error) {
      setSessionError(sessionId, describeError(error, `Could not run /${name}.`));
      return false;
    }
  }

  const input = useComposerInput({
    sessionId,
    initialContent,
    slashCommands: started && canUseSessionOptions ? (catalog?.slashCommands ?? []) : [],
    historyEntries: buildPromptHistoryEntries(items),
    blocked: composerBlocked(session, frozen),
    onSubmit: submit,
    onRunCommand: runCommand,
    onError: reportError,
    onContentChange,
  });

  return { input, picker: canUseSessionOptions ? picker : undefined };
}

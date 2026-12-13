import { ApiError, describeError, runSessionCommand, sendMessage } from "~/api/client";
import type { Item, Session } from "~/api/types";
import { ItemMessage } from "~/api/types";
import { findHarness } from "~/features/composer/harness-selection";
import { buildPromptHistoryEntries } from "~/features/composer/composer-prompt-history";
import { readImageAttachment } from "~/features/composer/read-image-attachment";
import { type ComposerMessage, useComposerInput } from "~/features/composer/use-composer-input";
import { useSessionModelPicker } from "~/features/composer/use-session-model-picker";
import { clearSessionError, setSessionError, upsertItem } from "~/state/sessions-store";

function describeSendFailure(error: unknown): string {
  if (error instanceof ApiError && error.status === 409) return "A turn is already running.";
  return describeError(error, "Could not send the message.");
}

function hasUserMessage(items: readonly Item[]): boolean {
  return items.some((item) => item.kind === ItemMessage && item.role === "user");
}

export function useChatComposer(session: Session | null, sessionId: string, items: Item[]) {
  const running = session?.running ?? false;
  const started = hasUserMessage(items);
  const picker = useSessionModelPicker(session, started);
  const catalog = picker.selection ? findHarness(picker.catalogs, picker.selection.harness) : null;

  function reportError(message: string | null) {
    if (message === null) clearSessionError(sessionId);
    else setSessionError(sessionId, message);
  }

  async function submit(message: ComposerMessage): Promise<boolean> {
    clearSessionError(sessionId);
    try {
      const attachments = await Promise.all(message.images.map(readImageAttachment));
      upsertItem(await sendMessage(sessionId, message.text, attachments));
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
    initialContent: null,
    slashCommands: started ? (catalog?.slashCommands ?? []) : [],
    historyEntries: buildPromptHistoryEntries(items),
    blocked: running,
    onSubmit: submit,
    onRunCommand: runCommand,
    onError: reportError,
  });

  return { input, picker };
}

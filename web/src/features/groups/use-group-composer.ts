import { describeError, sendGroupMessage } from "~/api/client";
import type { Group, Item } from "~/api/types";
import { groupComposerPlaceholder } from "~/features/groups/group-composer-text";
import { useMentionTargets } from "~/features/groups/use-mention-targets";
import { buildPromptHistoryEntries } from "~/features/composer/composer-prompt-history";
import { type ComposerMessage, useComposerInput } from "~/features/composer/use-composer-input";
import { clearSessionError, setSessionError, upsertItem } from "~/state/sessions-store";

export function useGroupComposer(group: Group, items: Item[]) {
  const sessionId = group.sessionId;
  const mentionTargets = useMentionTargets(sessionId);

  function reportError(message: string | null) {
    if (message === null) clearSessionError(sessionId);
    else setSessionError(sessionId, message);
  }

  async function submit(message: ComposerMessage): Promise<boolean> {
    clearSessionError(sessionId);
    try {
      upsertItem(await sendGroupMessage(group.id, message.text, message.attachmentIds));
      return true;
    } catch (error) {
      setSessionError(sessionId, describeError(error, "Could not send the message."));
      return false;
    }
  }

  return useComposerInput({
    sessionId: null,
    initialContent: null,
    slashCommands: [],
    historyEntries: buildPromptHistoryEntries(items),
    blocked: false,
    onSubmit: submit,
    onRunCommand: async () => false,
    onError: reportError,
    placeholder: groupComposerPlaceholder(group.botIds.length),
    mentionTargets,
  });
}

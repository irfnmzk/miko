import { useState } from "react";

import { createTask, describeError, openTaskThread } from "~/api/client";
import type { Bot, Task } from "~/api/types";
import { type ComposerMessage, useComposerInput } from "~/features/composer/use-composer-input";
import { useOpenThread } from "~/features/threads/use-open-thread";
import { upsertTask } from "~/state/tasks-store";

export const draftPlaceholder = "Write the first message";

export function useDraftComposer(bot: Bot, task: Task | null) {
  const openThread = useOpenThread();
  const [error, setError] = useState<string | null>(null);

  async function submit(message: ComposerMessage): Promise<boolean> {
    setError(null);
    try {
      const started =
        task === null
          ? await createTask(bot.id, message.text, message.attachmentIds)
          : await openTaskThread(task.id, message.text, message.attachmentIds);
      upsertTask(started);
      if (started.thread) openThread(bot.id, started.thread.id);
      return true;
    } catch (cause) {
      setError(describeError(cause, "Could not start the thread."));
      return false;
    }
  }

  const input = useComposerInput({
    sessionId: null,
    initialContent: null,
    slashCommands: [],
    historyEntries: [],
    blocked: false,
    onSubmit: submit,
    onRunCommand: async () => false,
    onError: setError,
    placeholder: draftPlaceholder,
  });

  return { input, error };
}

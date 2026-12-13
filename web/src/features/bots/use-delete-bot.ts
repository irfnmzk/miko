import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { deleteBot, describeError } from "~/api/client";
import type { Bot } from "~/api/types";
import { useActiveBotId } from "~/features/bots/use-sidebar-bots";
import { closeDeleteBotDialog, useBotDialogsStore } from "~/state/bot-dialogs-store";
import { removeBotFromStore } from "~/state/bots-store";

export function useDeleteBot() {
  const navigate = useNavigate();
  const activeBotId = useActiveBotId();
  const bot = useBotDialogsStore((state) => state.deleting);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function remove(target: Bot) {
    setDeleting(true);
    setError(null);
    try {
      await deleteBot(target.id);
      removeBotFromStore(target.id);
      closeDeleteBotDialog();
      if (target.id === activeBotId) await navigate({ to: "/" });
    } catch (cause) {
      setError(describeError(cause, `Could not delete ${target.name}.`));
    } finally {
      setDeleting(false);
    }
  }

  return {
    bot,
    deleting,
    error,
    confirm: () => {
      if (bot !== null && !deleting) void remove(bot);
    },
    cancel: () => {
      setError(null);
      closeDeleteBotDialog();
    },
  };
}

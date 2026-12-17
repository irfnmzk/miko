import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import type { WaitingItem } from "~/api/types";
import {
  answerCard,
  answerTakeover,
  dismissConnectionCard,
  rejectComputerCard,
  rejectSecretCard,
} from "~/api/client";
import { dismissAnswer } from "~/features/needs-you/dismiss-answer";
import { useOpenThread } from "~/features/threads/use-open-thread";
import { focusItem } from "~/state/focus-item-store";

export function useNeedsYouActions(botId: string | null) {
  const navigate = useNavigate();
  const openThread = useOpenThread();
  const [error, setError] = useState<string | null>(null);

  function open(item: WaitingItem) {
    focusItem(item.itemId);
    if (item.groupId !== "") {
      void navigate({ to: "/groups/$groupId", params: { groupId: item.groupId } });
      return;
    }
    if (item.threadId !== "" && botId !== null) {
      openThread(botId, item.threadId);
      return;
    }
    if (botId !== null) void navigate({ to: "/bots/$botId", params: { botId } });
  }

  async function dismiss(item: WaitingItem) {
    setError(null);
    const answer = dismissAnswer(item.kind);
    try {
      if (answer.kind === "takeover") {
        await answerTakeover(item.sessionId, item.itemId, answer.answer);
        return;
      }
      if (answer.kind === "connection") {
        await dismissConnectionCard(item.itemId);
        return;
      }
      if (answer.kind === "computer") {
        await rejectComputerCard(item.itemId);
        return;
      }
      if (answer.kind === "secret") {
        await rejectSecretCard(item.itemId);
        return;
      }
      await answerCard(item.sessionId, item.itemId, answer.answer);
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "Could not dismiss it.");
    }
  }

  return { open, dismiss, error };
}

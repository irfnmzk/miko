import { useState } from "react";

import type { BotOrderRequest } from "~/api/types";

import { describeError } from "@/api/connection";
import { ownChatList } from "@/bots/bot-list-rows";
import { type GroupPlace, orderAfterAction, orderAtPlace } from "@/bots/bot-order";
import { saveBotOrder } from "@/bots/save-bot-order";
import { liveOf } from "@/live/live-store";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

export function useBotOrder() {
  const [error, setError] = useState("");

  async function save(server: string, order: BotOrderRequest | null): Promise<void> {
    const connection = useWorkspacesStore.getState().connections[server];
    if (order === null || connection === undefined) return;
    setError("");
    try {
      await saveBotOrder(connection, order);
    } catch (failure) {
      setError(`Couldn't move the bot. ${describeError(failure, "Try again.")}`);
    }
  }

  function moveTo(server: string, botId: string, place: GroupPlace) {
    void save(server, orderAtPlace(ownChatList(liveOf(server)), botId, place));
  }

  function moveBy(server: string, botId: string, action: string) {
    void save(server, orderAfterAction(ownChatList(liveOf(server)), botId, action));
  }

  return { error, moveTo, moveBy };
}

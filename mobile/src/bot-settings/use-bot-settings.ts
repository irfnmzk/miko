import { useState } from "react";

import type { UpdateBotRequest } from "~/api/types";

import { describeError } from "@/api/connection";
import { deleteBot, updateBot } from "@/api/endpoints";
import { removeBot, upsertBot } from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { useConnection } from "@/workspaces/server-context";

export function useBotSettings(botId: string) {
  const connection = useConnection();
  const bot = useLive((live) => live.bots.find((known) => known.id === botId));
  const myId = useLive((live) => live.myId);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function update(request: UpdateBotRequest): Promise<void> {
    setError("");
    try {
      upsertBot(connection.server, await updateBot(connection, botId, request));
    } catch (failure) {
      setError(describeError(failure, "Couldn't save the change."));
    }
  }

  async function remove(onDeleted: () => void): Promise<void> {
    setError("");
    setBusy(true);
    try {
      await deleteBot(connection, botId);
      removeBot(connection.server, botId);
      onDeleted();
    } catch (failure) {
      setError(describeError(failure, "Couldn't delete the bot."));
    } finally {
      setBusy(false);
    }
  }

  return {
    bot,
    owner: bot !== undefined && myId !== "" && bot.ownerId === myId,
    myId,
    error,
    busy,
    update,
    remove,
  };
}

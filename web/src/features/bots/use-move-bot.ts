import { useState } from "react";

import { describeError, dismissMove, moveBot } from "~/api/client";
import type { Bot } from "~/api/types";
import { isMoving } from "~/features/bots/move-text";

export function useMoveBot(bot: Bot) {
  const [error, setError] = useState<string | null>(null);
  const move = bot.move;
  const moving = isMoving(bot);

  async function start(computerId: string, force: boolean) {
    setError(null);
    try {
      await moveBot(bot.id, computerId, force);
    } catch (caught) {
      setError(describeError(caught, "Could not move the bot."));
    }
  }

  return {
    move,
    moving,
    error,
    choose: (computerId: string) => {
      if (computerId !== bot.computerId) void start(computerId, false);
    },
    forceMove: () => {
      if (move !== undefined) void start(move.computerId, true);
    },
    dismiss: () => {
      void dismissMove(bot.id).catch((caught: unknown) => {
        setError(describeError(caught, "Could not dismiss."));
      });
    },
  };
}

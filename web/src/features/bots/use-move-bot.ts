import { useState } from "react";

import { describeError, dismissMove, moveBot, releaseBotComputer } from "~/api/client";
import type { Bot } from "~/api/types";
import { isMoving, noComputerValue } from "~/features/bots/move-text";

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

  async function release() {
    setError(null);
    try {
      await releaseBotComputer(bot.id);
    } catch (caught) {
      setError(describeError(caught, "Could not release the computer."));
    }
  }

  return {
    move,
    moving,
    error,
    choose: (computerId: string) => {
      if (computerId === bot.computerId) return;
      if (computerId === noComputerValue) void release();
      else void start(computerId, false);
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

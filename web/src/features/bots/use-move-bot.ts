import { useState } from "react";

import { describeError, dismissMove, moveBot, releaseBotComputer } from "~/api/client";
import type { Bot } from "~/api/types";
import { isMoving, noComputerValue } from "~/features/bots/move-text";

export function useMoveBot(bot: Bot) {
  const [error, setError] = useState<string | null>(null);
  const [chosenComputerId, setChosenComputerId] = useState<string | null>(null);
  const move = bot.move;
  const moving = isMoving(bot);

  async function start(computerId: string) {
    setError(null);
    try {
      await moveBot(bot.id, computerId);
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
    chosenComputerId,
    choose: (computerId: string) => {
      if (computerId === bot.computerId) return;
      if (computerId === noComputerValue) void release();
      else setChosenComputerId(computerId);
    },
    confirmMove: () => {
      if (chosenComputerId !== null) void start(chosenComputerId);
      setChosenComputerId(null);
    },
    cancelMove: () => setChosenComputerId(null),
    dismiss: () => {
      void dismissMove(bot.id).catch((caught: unknown) => {
        setError(describeError(caught, "Could not dismiss."));
      });
    },
  };
}

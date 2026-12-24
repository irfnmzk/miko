import { useState } from "react";

import type { Bot } from "~/api/types";
import { MoveFailed } from "~/api/types";
import {
  choosableComputers,
  computerName,
  isMoving,
  moveProgressText,
  noComputerValue,
} from "~/features/bots/move-text";

import { describeError } from "@/api/connection";
import { dismissMove, moveBot, releaseComputer } from "@/api/endpoints";
import { useLive } from "@/live/use-live";
import { confirm } from "@/ui/dialog";
import { useConnection } from "@/workspaces/server-context";

const moveWarning =
  "Moving can lose some work. Files that weren't saved yet, files on a PC and browser logins stay behind.";

export function useComputerChoice(botId: string) {
  const connection = useConnection();
  const bot = useLive((live) => live.bots.find((known) => known.id === botId));
  const computers = useLive((live) => live.computers);
  const [error, setError] = useState("");

  async function run(action: () => Promise<void>, fallback: string) {
    setError("");
    try {
      await action();
    } catch (failure) {
      setError(describeError(failure, fallback));
    }
  }

  function askToMove(current: Bot, computerId: string) {
    confirm({
      title: `Move ${current.name} to ${computerName(computers, computerId)}?`,
      message: moveWarning,
      confirmText: "Move",
      onConfirm: () =>
        void run(() => moveBot(connection, current.id, computerId), "Couldn't move the bot."),
    });
  }

  const move = bot?.move;
  return {
    bot,
    computers: bot ? choosableComputers(computers, bot.ownerId) : [],
    moving: bot ? isMoving(bot) : false,
    progress: move && bot && isMoving(bot) ? moveProgressText(move, computers) : "",
    failure: move?.step === MoveFailed ? move.error : "",
    error,
    choose: (computerId: string) => {
      if (bot === undefined || computerId === bot.computerId) return;
      if (computerId !== noComputerValue) {
        askToMove(bot, computerId);
        return;
      }
      void run(() => releaseComputer(connection, bot.id), "Couldn't release the computer.");
    },
    dismiss: () => void run(() => dismissMove(connection, botId), "Couldn't dismiss."),
  };
}

import { computerChipText, isMoving } from "~/features/bots/move-text";

import { useLive } from "@/live/use-live";
import { canChangeOptions, modelControlText } from "@/options/composer-options";

export function useComposerOptions(sessionId: string, botId: string) {
  const bot = useLive((live) => live.bots.find((known) => known.id === botId));
  const myId = useLive((live) => live.myId);
  const catalogs = useLive((live) => live.harnesses);
  const computers = useLive((live) => live.computers);
  const session = useLive((live) => live.sessions[sessionId]);
  return {
    shown: canChangeOptions(bot, myId),
    model: modelControlText(catalogs, session),
    computerText: bot ? computerChipText(bot, computers) : "",
    moving: bot ? isMoving(bot) : false,
  };
}

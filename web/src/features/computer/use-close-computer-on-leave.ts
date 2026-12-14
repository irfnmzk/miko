import { useEffect } from "react";

import { closeBotComputer, useBotComputerStore } from "~/state/bot-computer-store";

export function useCloseComputerOnLeave(botId: string) {
  useEffect(
    () => () => {
      if (useBotComputerStore.getState().openBotId === botId) closeBotComputer();
    },
    [botId],
  );
}

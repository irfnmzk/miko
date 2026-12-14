import { useEffect } from "react";

import { holdBotScreen } from "~/api/client";

const renewEveryMs = 30_000;

function holdQuietly(botId: string, held: boolean) {
  holdBotScreen(botId, held).catch(() => undefined);
}

export function useHoldScreen(botId: string, control: boolean) {
  useEffect(() => {
    if (!control) return undefined;
    holdQuietly(botId, true);
    const renewal = setInterval(() => holdQuietly(botId, true), renewEveryMs);
    return () => {
      clearInterval(renewal);
      holdQuietly(botId, false);
    };
  }, [botId, control]);
}

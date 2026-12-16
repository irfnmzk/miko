import { useState } from "react";

import { describeError } from "~/api/client";
import type { Bot, ThreadSettings } from "~/api/types";
import { saveBot } from "~/features/bots/bot-updates";

export function useThreadSettings(bot: Bot) {
  const [error, setError] = useState<string | null>(null);

  async function change(next: Partial<ThreadSettings>) {
    setError(null);
    try {
      await saveBot(bot.id, { threads: { ...bot.threads, ...next } });
    } catch (cause) {
      setError(describeError(cause, "Could not save the thread settings."));
    }
  }

  return { settings: bot.threads, change, error };
}

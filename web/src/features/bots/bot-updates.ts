import { updateBot } from "~/api/client";
import type { Bot, UpdateBotRequest } from "~/api/types";
import { upsertBot } from "~/state/bots-store";

export async function saveBot(botId: string, change: UpdateBotRequest): Promise<Bot> {
  const updated = await updateBot(botId, change);
  upsertBot(updated);
  return updated;
}

function reportFailure(error: unknown) {
  console.error("Could not update the bot.", error);
}

export function togglePinned(bot: Bot) {
  saveBot(bot.id, { pinned: !bot.pinned }).catch(reportFailure);
}

export function toggleHidden(bot: Bot) {
  saveBot(bot.id, { hidden: !bot.hidden }).catch(reportFailure);
}

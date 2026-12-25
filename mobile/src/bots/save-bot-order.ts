import type { Bot, BotOrderRequest } from "~/api/types";
import { botsAfterOrder } from "~/features/chats/chat-order";

import type { Connection } from "@/api/connection";
import { orderBots } from "@/api/endpoints";
import { liveOf, replaceBots } from "@/live/live-store";

export function botsWithPlacesFrom(bots: readonly Bot[], before: readonly Bot[]): Bot[] {
  const places = new Map(before.map((bot) => [bot.id, bot]));
  return bots.map((bot) => {
    const place = places.get(bot.id);
    if (place === undefined) return bot;
    const { position, pinned, sectionId } = place;
    return { ...bot, position, pinned, sectionId };
  });
}

export async function saveBotOrder(connection: Connection, order: BotOrderRequest): Promise<void> {
  const { server } = connection;
  const before = liveOf(server).bots;
  replaceBots(server, botsAfterOrder(before, order));
  try {
    await orderBots(connection, order);
  } catch (failure) {
    replaceBots(server, botsWithPlacesFrom(liveOf(server).bots, before));
    throw failure;
  }
}

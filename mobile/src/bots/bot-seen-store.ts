import { create } from "zustand";

import type { Bot } from "~/api/types";
import { type SeenTimes, withBaselines, withSeen } from "~/features/bots/bot-unread";

import { readSecret, writeSecret } from "@/workspaces/secret-storage";

const botSeenKey = "bot-seen-at";

type SeenByServer = Readonly<Record<string, SeenTimes>>;

function isSeenTimes(value: unknown): value is SeenTimes {
  if (typeof value !== "object" || value === null) return false;
  return Object.values(value).every((time) => typeof time === "string");
}

function isSeenByServer(value: unknown): value is SeenByServer {
  if (typeof value !== "object" || value === null) return false;
  return Object.values(value).every(isSeenTimes);
}

export const useBotSeenStore = create<{ seenByServer: SeenByServer }>(() => ({
  seenByServer: {},
}));

function replaceSeen(server: string, next: SeenTimes): boolean {
  const current = useBotSeenStore.getState().seenByServer[server] ?? {};
  if (next === current) return false;
  useBotSeenStore.setState((state) => ({
    seenByServer: { ...state.seenByServer, [server]: next },
  }));
  return true;
}

async function saveSeen(): Promise<void> {
  await writeSecret(botSeenKey, JSON.stringify(useBotSeenStore.getState().seenByServer));
}

export async function loadBotSeen(): Promise<void> {
  try {
    const stored: unknown = JSON.parse((await readSecret(botSeenKey)) ?? "{}");
    useBotSeenStore.setState({ seenByServer: isSeenByServer(stored) ? stored : {} });
  } catch {
    useBotSeenStore.setState({ seenByServer: {} });
  }
}

export async function rememberBots(server: string, bots: readonly Bot[]): Promise<void> {
  const seen = useBotSeenStore.getState().seenByServer[server] ?? {};
  if (replaceSeen(server, withBaselines(seen, bots))) await saveSeen();
}

export async function markBotSeen(server: string, bot: Bot): Promise<void> {
  const seen = useBotSeenStore.getState().seenByServer[server] ?? {};
  if (replaceSeen(server, withSeen(seen, bot, new Date()))) await saveSeen();
}

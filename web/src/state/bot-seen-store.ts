import { create } from "zustand";

import type { Bot } from "~/api/types";
import { type SeenTimes, withBaselines, withSeen } from "~/features/bots/bot-unread";

const storageKey = "miko:bot-seen-at";

function isSeenTimes(value: unknown): value is SeenTimes {
  if (typeof value !== "object" || value === null) return false;
  return Object.values(value).every((entry) => typeof entry === "string");
}

function readSeen(): SeenTimes {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(storageKey) ?? "{}");
    return isSeenTimes(stored) ? stored : {};
  } catch {
    return {};
  }
}

function writeSeen(seen: SeenTimes) {
  try {
    localStorage.setItem(storageKey, JSON.stringify(seen));
  } catch (error) {
    console.error("Could not remember which bot replies were read.", error);
  }
}

export const useBotSeenStore = create<{ seen: SeenTimes }>(() => ({ seen: readSeen() }));

function replaceSeen(next: SeenTimes) {
  if (next === useBotSeenStore.getState().seen) return;
  useBotSeenStore.setState({ seen: next });
  writeSeen(next);
}

export function rememberNewBots(bots: readonly Bot[]) {
  replaceSeen(withBaselines(useBotSeenStore.getState().seen, bots));
}

export function markBotSeen(bot: Bot) {
  replaceSeen(withSeen(useBotSeenStore.getState().seen, bot, new Date()));
}

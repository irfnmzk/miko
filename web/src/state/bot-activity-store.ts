import { create } from "zustand";

const storageKey = "miko:show-bot-activity";

function readShowActivity(): boolean {
  try {
    return localStorage.getItem(storageKey) === "true";
  } catch {
    return false;
  }
}

function writeShowActivity(show: boolean) {
  try {
    localStorage.setItem(storageKey, String(show));
  } catch (error) {
    console.error("Could not remember the bot activity setting.", error);
  }
}

export const useBotActivityStore = create<{ show: boolean }>(() => ({
  show: readShowActivity(),
}));

export function setShowBotActivity(show: boolean) {
  useBotActivityStore.setState({ show });
  writeShowActivity(show);
}

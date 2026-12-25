import { create } from "zustand";

import { readSecret, writeSecret } from "@/workspaces/secret-storage";

const showActivityKey = "show-bot-activity";

export const useBotActivityStore = create<{ show: boolean }>(() => ({ show: false }));

export async function loadBotActivity(): Promise<void> {
  const saved = await readSecret(showActivityKey);
  useBotActivityStore.setState({ show: saved === "true" });
}

export async function setShowBotActivity(show: boolean): Promise<void> {
  useBotActivityStore.setState({ show });
  await writeSecret(showActivityKey, String(show));
}

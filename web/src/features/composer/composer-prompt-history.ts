import type { Item } from "~/api/types";
import { ItemMessage } from "~/api/types";

export interface PromptHistoryEntry {
  id: string;
  prompt: string;
}

export interface PromptHistoryPosition {
  entryId: string;
  recalled: string;
}

export interface PromptHistoryStep {
  position: PromptHistoryPosition | null;
  prompt: string;
}

export function buildPromptHistoryEntries(items: readonly Item[]): PromptHistoryEntry[] {
  const entries: PromptHistoryEntry[] = [];
  for (const item of items) {
    if (item.kind !== ItemMessage || item.role !== "user") continue;
    const prompt = item.text.trim();
    if (prompt.length === 0) continue;
    const entry = { id: item.id, prompt };
    if (entries.at(-1)?.prompt === prompt) {
      entries[entries.length - 1] = entry;
      continue;
    }
    entries.push(entry);
  }
  return entries;
}

function findActive(entries: readonly PromptHistoryEntry[], position: PromptHistoryPosition) {
  const byId = entries.findIndex((entry) => entry.id === position.entryId);
  if (byId >= 0) return byId;
  return entries.findLastIndex((entry) => entry.prompt === position.recalled);
}

function recall(entry: PromptHistoryEntry): PromptHistoryStep {
  return { position: { entryId: entry.id, recalled: entry.prompt }, prompt: entry.prompt };
}

export function stepPromptHistory(input: {
  direction: "backward" | "forward";
  entries: readonly PromptHistoryEntry[];
  position: PromptHistoryPosition | null;
  currentPrompt: string;
}): PromptHistoryStep | null {
  const { entries, position, currentPrompt } = input;
  const activeIndex =
    position && position.recalled === currentPrompt ? findActive(entries, position) : -1;

  if (input.direction === "backward") {
    if (activeIndex < 0 && currentPrompt.length > 0) return null;
    const entry = entries[activeIndex < 0 ? entries.length - 1 : activeIndex - 1];
    return entry ? recall(entry) : null;
  }

  if (activeIndex < 0) return null;
  const entry = entries[activeIndex + 1];
  if (!entry) return { position: null, prompt: "" };
  return recall(entry);
}

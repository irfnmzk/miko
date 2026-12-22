import type { JSONContent } from "@tiptap/core";
import { create } from "zustand";

interface BotDraftState {
  drafts: Record<string, JSONContent>;
}

export const useBotDraftStore = create<BotDraftState>(() => ({ drafts: {} }));

export function botDraft(sessionId: string): JSONContent | null {
  return useBotDraftStore.getState().drafts[sessionId] ?? null;
}

export function saveBotDraft(sessionId: string, content: JSONContent | null) {
  useBotDraftStore.setState((state) => {
    if (content === null) {
      if (!(sessionId in state.drafts)) return state;
      const { [sessionId]: _, ...drafts } = state.drafts;
      return { drafts };
    }
    return { drafts: { ...state.drafts, [sessionId]: content } };
  });
}

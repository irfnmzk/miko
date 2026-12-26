import { create } from "zustand";

interface ComposerDraftState {
  drafts: Record<string, string>;
}

export const useComposerDraftStore = create<ComposerDraftState>(() => ({ drafts: {} }));

export function composerDraft(sessionId: string): string | null {
  return useComposerDraftStore.getState().drafts[sessionId] ?? null;
}

export function saveComposerDraft(sessionId: string, text: string): void {
  useComposerDraftStore.setState((state) => {
    if (text === "") {
      if (!(sessionId in state.drafts)) return state;
      const { [sessionId]: _, ...drafts } = state.drafts;
      return { drafts };
    }
    return { drafts: { ...state.drafts, [sessionId]: text } };
  });
}

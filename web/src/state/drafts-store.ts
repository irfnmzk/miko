import type { JSONContent } from "@tiptap/core";
import { create } from "zustand";

import type { SelectionRequest } from "~/api/types";

export type DraftMode = "local" | "worktree";

export interface Draft {
  id: string;
  projectId: string;
  mode: DraftMode;
  branch: string;
  baseBranch: string | null;
  text: string;
  content: JSONContent | null;
  selection: SelectionRequest | null;
  error: string | null;
}

interface DraftsState {
  drafts: Record<string, Draft>;
}

export const useDraftsStore = create<DraftsState>(() => ({ drafts: {} }));

export function emptyDraft(id: string, projectId = ""): Draft {
  return {
    id,
    projectId,
    mode: "local",
    branch: "",
    baseBranch: null,
    text: "",
    content: null,
    selection: null,
    error: null,
  };
}

export function createDraft(id: string, projectId: string) {
  useDraftsStore.setState((state) => ({
    drafts: { ...state.drafts, [id]: emptyDraft(id, projectId) },
  }));
}

export function updateDraft(id: string, patch: Partial<Omit<Draft, "id">>) {
  useDraftsStore.setState((state) => {
    const current = state.drafts[id] ?? emptyDraft(id);
    return { drafts: { ...state.drafts, [id]: { ...current, ...patch } } };
  });
}

export function deleteDraft(id: string) {
  useDraftsStore.setState((state) => {
    const drafts = { ...state.drafts };
    delete drafts[id];
    return { drafts };
  });
}

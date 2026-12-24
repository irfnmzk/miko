import { create } from "zustand";

import type { AvailableUpdate } from "@/updates/release";

export type UpdatePhase = "idle" | "permission" | "downloading" | "installing" | "failed";

interface UpdatesState {
  available: AvailableUpdate | null;
  checkedAt: number;
  phase: UpdatePhase;
  progress: number;
  error: string;
}

export const useUpdatesStore = create<UpdatesState>(() => ({
  available: null,
  checkedAt: 0,
  phase: "idle",
  progress: 0,
  error: "",
}));
